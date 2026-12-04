# frontend/components/workspace/members

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## leaderless-tracks-banner.tsx

### `export function LeaderlessTracksBanner({ workspaceId, tracks }: LeaderlessTracksBannerP...`

contract-phase4.md 4c: a track loses its lead when they leave/are removed;
new assignments against that track are blocked (ErrTrackLeaderless) until a
manager sets a new one. Surfaced here so managers see it without having to
discover the block the next time they try to assign someone.
