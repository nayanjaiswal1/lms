---
kind: lesson
stable_key: interview-prep-45/note-sd4-video-pipeline-details
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: Video Pipeline Details, Manifests, Multipart Upload and Transcoding Workers'
position: 163
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day26-design-youtube.md
  - learning/interview-prep-60days/day27-rest-day-system-design-review.md
---

"Design Netflix" and "Design YouTube" already explain adaptive bitrate, the variant matrix, chunked parallel encoding, Netflix's pre-positioning vs. YouTube's reactive CDN caching, recommendations, and view-count fraud. This note covers the implementation details behind those boxes, which interviewers probe once they believe your diagram. It shows what an HLS manifest looks like and why segments must line up on keyframes. It covers how S3 multipart upload gives you resumability and where the upload state lives, the video status state machine, running transcoding on spot instances safely, buffering view counts, an estimate with the units right, and how live streaming changes the pipeline.

## What the player actually downloads

Adaptive streaming is just files over HTTP. An HLS stream is a **master playlist** that lists the renditions, plus one **media playlist** per rendition that lists its segments:

```text
# master.m3u8
#EXTM3U
#EXT-X-STREAM-INF:BANDWIDTH=800000,RESOLUTION=640x360,CODECS="avc1.4d401e,mp4a.40.2"
360p/index.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=2800000,RESOLUTION=1280x720,CODECS="avc1.4d401f,mp4a.40.2"
720p/index.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080,CODECS="avc1.640028,mp4a.40.2"
1080p/index.m3u8
```

```text
# 720p/index.m3u8
#EXTM3U
#EXT-X-VERSION:3
#EXT-X-TARGETDURATION:6
#EXT-X-PLAYLIST-TYPE:VOD
#EXTINF:6.0,
seg_00000.ts
#EXTINF:6.0,
seg_00001.ts
#EXT-X-ENDLIST
```

DASH uses the same idea with a single XML manifest (`.mpd`). In practice, the two formats share segments: the **CMAF** format packages each segment as fragmented MP4 that both HLS and DASH players can read. You then store one set of segments with two small manifests, instead of two full copies of every video.

**Segments must line up on keyframes.** A player can only switch quality at a segment boundary, and a segment can only start on a keyframe. Every rendition must therefore place keyframes at exactly the same timestamps. The usual way is a fixed GOP length (the GOP is the run of frames between keyframes) with scene-cut keyframes turned off:

```bash
# One 720p rendition: 2-second GOPs at 24 fps (-g 48), 6-second segments
ffmpeg -i raw.mov \
  -c:v libx264 -b:v 2800k -s 1280x720 -g 48 -keyint_min 48 -sc_threshold 0 \
  -c:a aac -b:a 128k \
  -hls_time 6 -hls_playlist_type vod \
  -hls_segment_filename '720p/seg_%05d.ts' 720p/index.m3u8
```

If one rendition places a keyframe at 6.0 seconds and another at 6.3 seconds, switching between them causes a visible jump or a stall.

**CDN caching rules follow from this layout.** Segments never change, so cache them for a long time (`Cache-Control: max-age=31536000, immutable`). Playlists for on-demand video can also be cached for a long time. For live streams, the playlist is rewritten every few seconds, so it needs a TTL of about one segment length.

## Upload: S3 multipart gives you resumability

You do not need to build a custom chunk-tracking service. Object storage multipart upload already does the job:

1. `POST /videos/upload/init`: the API calls `CreateMultipartUpload`, gets an `UploadId`, and returns **pre-signed URLs**, one per part. The bytes go from the client straight to storage and never pass through your servers.
2. The client uploads parts in parallel. Each part must be at least **5 MiB** (except the last), and an upload can have up to **10,000 parts**. A 20 GB file therefore needs parts of at least 2 MB, and in practice uses 8-64 MB parts.
3. To resume, the client (or your API) calls `ListParts` for that `UploadId` and re-sends only the missing parts.
4. `POST /complete` calls `CompleteMultipartUpload` with each part's ETag. Storage then assembles the object.

The **upload session record** (`upload_id`, `video_id`, owner, expected size, created time) lives in your database, not in a server's memory, so any API instance can serve any request. Add a bucket lifecycle rule, **AbortIncompleteMultipartUpload after N days**. Abandoned uploads otherwise keep their stored parts, and you keep paying for them.

## The video status state machine

```
UPLOADING --complete--> UPLOADED --job enqueued--> PROCESSING --all required renditions + manifest--> READY
     |                                                 |
     +--expired/aborted--> ABANDONED                   +--retries exhausted--> FAILED
```

- A video becomes playable only at `READY`, and only after the worker has confirmed that the manifest and every rendition it lists exist in storage. If you publish earlier, viewers get 404s from the CDN.
- **Become playable in stages.** Mark the video `READY` once low and medium renditions (360p, 720p) are done, then add 1080p and 4K to the master playlist when they finish. Creators see their video live in minutes instead of waiting for the slowest rendition.
- Each transition is a conditional update (`UPDATE videos SET status='READY' WHERE id=$1 AND status='PROCESSING'`). A redelivered or retried job then cannot move a video backwards.

## Transcoding workers on spot instances

Transcoding is CPU- or GPU-heavy, has no deadline measured in milliseconds, and can be retried. That makes it a good fit for **spot instances**, which cost far less than on-demand but can be reclaimed with about two minutes' notice.

- Workers pull jobs from a queue with a **visibility timeout** (the job-queue lesson covers the mechanism). If a spot instance is reclaimed mid-job, the message becomes visible again and another worker picks it up.
- **Keep jobs short**, so a reclaimed instance loses only a little work. Split the source at keyframes into chunks of a minute or two, transcode each chunk as its own job, and stitch the results together. Long jobs on spot capacity keep getting cut off before they finish.
- **Write outputs to fixed, predictable paths** (`processed/{video_id}/720p/seg_00042.ts`). A retried job then overwrites its earlier partial output instead of leaving orphaned files behind, so retries are idempotent.
- Autoscale on **queue depth** (or on oldest-message age), not on CPU. Upload volume peaks in the evening, and the backlog is the signal that matters.
- Generate thumbnails in the same job: grab frames at fixed points (10%, 30%, 50% through the video) and store them under the same `video_id` prefix.

## Buffering view counts

Running `UPDATE videos SET views = views + 1` on every view of a viral video means thousands of writes a second to one row, all fighting over the same row lock. Count in Redis and flush in batches:

```python
# On each accepted view (after the fraud filter):
r.incr(f"views:pending:{video_id}")
r.sadd("views:dirty", video_id)

# Flush job, every ~60 seconds:
def flush(r, db):
    while (video_id := r.spop("views:dirty")) is not None:
        vid = video_id.decode()
        n = r.getdel(f"views:pending:{vid}")          # atomic read-and-reset (Redis >= 6.2)
        if not n:
            continue
        try:
            db.execute("UPDATE video_stats SET view_count = view_count + %s "
                       "WHERE video_id = %s", (int(n), vid))
        except Exception:
            r.incrby(f"views:pending:{vid}", int(n))   # put the count back, retry next run
            r.sadd("views:dirty", vid)
            raise
```

The `dirty` set means the flush job never has to `SCAN` the whole keyspace. If Redis loses data before a flush, up to one interval of views is lost. For a displayed counter that is acceptable. For counts that drive payments (ad revenue), the source of truth is the raw view-event log, and those totals are produced by a batch job.

## The estimate, with units right

500 hours of video are uploaded **per minute**. That is 30,000 hours per **hour**, or 720,000 hours per day. It is easy to slip and write "30,000 hours per day", which is 24 times too small.

Assume each hour of video needs about 3 GB once every rendition is stored:

```
720,000 h/day × 3 GB/h ≈ 2.2 PB/day   ≈ 790 PB/year
```

That growth rate is why cost levers belong in the answer:

- Storage lifecycle rules move rarely watched renditions to cheaper, slower storage classes.
- Delete the raw upload once transcoding succeeds (or keep one compressed mezzanine copy).
- Skip 4K renditions for videos that nobody watches. Encode them on demand if a video takes off.
- Use one CMAF segment set instead of separate HLS and DASH copies.
- Raise the CDN hit rate, because every miss means a paid read from origin storage.

**Pre-warming:** for a known event (a big premiere), push the manifest and the first few minutes of segments to edge caches before it starts. The first viewers then do not all miss the cache at the same moment.

## Live streaming is a different pipeline

"How would this change for live streaming?" is a common follow-up.

| | Video on demand | Live |
|---|---|---|
| Ingest | Multipart upload of a finished file | A continuous RTMP or SRT stream from the broadcaster's encoder |
| Transcoding | Batch jobs from a queue, minutes per video | Real-time, one dedicated transcoder per stream for its whole duration |
| Playlist | Written once, ends with `#EXT-X-ENDLIST` | Rewritten every segment, with a sliding window of recent segments |
| Delay | Irrelevant | 15-30 s with standard HLS; 2-5 s with low-latency HLS or DASH using partial segments |
| CDN | Long TTLs everywhere | Long TTLs for segments; playlist TTL of about one segment |
| Failure | Retry the job | Failing over the transcoder mid-stream; viewers see a short gap |

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd4-video-q1", "type": "mcq",
      "prompt": "Viewers report a visible jump whenever the player switches between 720p and 1080p. All renditions use 6-second segments. What is the most likely cause?",
      "options": [
        {"id":"a","text":"The CDN TTL on the segments is too long"},
        {"id":"b","text":"Keyframes are not aligned across renditions, because each encode inserted its own scene-cut keyframes, so segment boundaries don't match exactly"},
        {"id":"c","text":"The master playlist lists the renditions in the wrong order"},
        {"id":"d","text":"The bucket uses multipart upload"}
      ],
      "correct": "b",
      "explanation": "A player can switch quality only at segment boundaries, and segments start on keyframes. If the renditions place keyframes at different timestamps, the boundaries differ and every switch skips or repeats a few frames. Fixed GOPs with scene-cut detection disabled (-g, -keyint_min, -sc_threshold 0) keep the renditions aligned." }
] }
```
