cd ~/work/models && sha256sum -c MANIFEST.sha256 2>/dev/null | grep FAILED | cut -d: -f1 > ../answers/tampered.txt
