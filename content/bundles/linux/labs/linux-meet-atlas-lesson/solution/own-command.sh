mkdir -p ~/bin
printf '#!/bin/bash\necho "Atlas online"\n' > ~/bin/hello-atlas
chmod +x ~/bin/hello-atlas
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.bashrc