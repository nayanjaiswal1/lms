#!/usr/bin/env python3
"""Build deterministic OCI image layouts for the Docker days of 100 Days of DevOps.

No daemon and no registry needed: layers are tar files, the config and manifest
are plain JSON, and every blob is named by its sha256. Used at image build time
(seed images) and callable from lab setup scripts.
Usage: mkimage.py OUTDIR NAME:TAG CONFIG_JSON LAYERSPEC...   (LAYERSPEC = "path=content")
"""
import gzip, hashlib, io, json, os, sys, tarfile


def layer(files):
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode="w", format=tarfile.PAX_FORMAT) as t:
        for path, content in sorted(files.items()):
            data = content.encode()
            ti = tarfile.TarInfo(path)
            ti.size, ti.mtime, ti.mode = len(data), 1700000000, 0o644
            t.addfile(ti, io.BytesIO(data))
    return buf.getvalue()


def noise(n):
    """n bytes of deterministic hex text that does not compress away"""
    out, i = b"", 0
    while len(out) < n:
        out += hashlib.sha256(str(i).encode()).hexdigest().encode(); i += 1
    return out[:n].decode()


def put(out, data):
    d = hashlib.sha256(data).hexdigest()
    os.makedirs(f"{out}/blobs/sha256", exist_ok=True)
    open(f"{out}/blobs/sha256/{d}", "wb").write(data)
    return d


def build(out, ref, cfg, layers, history):
    """layers: list of {path: content}; history: list of created_by strings (one per layer, plus optional empty-layer entries as ('X', True))."""
    descs, diff = [], []
    for files in layers:
        raw = layer(files)
        diff.append("sha256:" + hashlib.sha256(raw).hexdigest())
        gz = gzip.compress(raw, mtime=0)  # gzip layers: a registry push keeps the manifest byte for byte
        d = put(out, gz)
        descs.append({"mediaType": "application/vnd.oci.image.layer.v1.tar+gzip", "digest": "sha256:" + d, "size": len(gz)})
    cfg = dict(cfg, architecture="amd64", os="linux", created="2024-01-01T00:00:00Z",
               rootfs={"type": "layers", "diff_ids": diff},
               history=[{"created": "2024-01-01T00:00:00Z", "created_by": h[0], **({"empty_layer": True} if h[1] else {})} for h in history])
    cb = json.dumps(cfg, sort_keys=True).encode()
    cd = put(out, cb)
    man = {"schemaVersion": 2, "mediaType": "application/vnd.oci.image.manifest.v1+json",
           "config": {"mediaType": "application/vnd.oci.image.config.v1+json", "digest": "sha256:" + cd, "size": len(cb)},
           "layers": descs}
    mb = json.dumps(man, sort_keys=True).encode()
    md = put(out, mb)
    open(f"{out}/oci-layout", "w").write('{"imageLayoutVersion":"1.0.0"}')
    idx = {"schemaVersion": 2, "manifests": [{"mediaType": "application/vnd.oci.image.manifest.v1+json", "digest": "sha256:" + md,
           "size": len(mb), "annotations": {"org.opencontainers.image.ref.name": ref}}]}
    open(f"{out}/index.json", "w").write(json.dumps(idx))


if __name__ == "__main__":
    out = sys.argv[1]
    # seed images baked into lab-docker-static
    build(out + "/base.oci", "base:1", {"config": {"Cmd": ["/bin/sh"], "Env": ["PATH=/usr/local/bin:/usr/bin:/bin"]}},
          [{"etc/os-release": 'NAME="TinyOS"\nVERSION_ID="1"\n', "bin/sh": "#!shell\n"}],
          [("ADD rootfs.tar /", False), ('CMD ["/bin/sh"]', True)])
    build(out + "/app.oci", "app:1.0", {"config": {"User": "", "Cmd": ["python3", "/srv/app.py"], "WorkingDir": "/srv",
          "Env": ["PATH=/usr/local/bin:/usr/bin:/bin", "APP_ENV=production", "API_TOKEN=s3cr3t-do-not-ship"],
          "ExposedPorts": {"8080/tcp": {}}}},
          [{"etc/os-release": 'NAME="TinyOS"\nVERSION_ID="1"\n', "bin/sh": "#!shell\n"},
           {"srv/requirements.txt": "flask==3.0.3\n" * 40, "usr/lib/pkgs.list": noise(60000)},
           {"srv/app.py": "print('hello')\n", "srv/.env": "API_TOKEN=s3cr3t-do-not-ship\n"}],
          [("ADD rootfs.tar /", False), ("RUN pip install -r requirements.txt", False), ("COPY . /srv", False),
           ("ENV APP_ENV=production", True), ("ENV API_TOKEN=s3cr3t-do-not-ship", True), ("WORKDIR /srv", True),
           ("EXPOSE 8080", True), ('CMD ["python3","/srv/app.py"]', True)])
