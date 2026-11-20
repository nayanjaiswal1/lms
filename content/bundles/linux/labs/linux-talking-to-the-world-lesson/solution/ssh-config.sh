mkdir -p ~/.ssh && chmod 700 ~/.ssh
printf 'Host atlas\n    HostName 10.0.0.42\n    User deploy\n    Port 2222\n    IdentityFile ~/.ssh/atlas_ed25519\n' > ~/.ssh/config
chmod 600 ~/.ssh/config
