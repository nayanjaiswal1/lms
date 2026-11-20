D=/home/labuser/work/day-88/svc
cat > "$D/tools.py" <<'EOT'
import os


def file_size(name):
    """Size of a file in bytes."""
    return os.path.getsize(name)
EOT
sed -i 's/yaml.load(fh)/yaml.safe_load(fh)/' "$D/config.py"
sed -i 's/hashlib.md5/hashlib.sha256/; s/hashlib.sha1/hashlib.sha256/' "$D/auth.py"
