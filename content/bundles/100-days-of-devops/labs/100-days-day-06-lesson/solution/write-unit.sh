cat > /home/labuser/work/day-06/hello.service <<'U'
[Unit]
Description=Hello demo service

[Service]
ExecStart=/home/labuser/work/day-06/hello.sh
Restart=on-failure

[Install]
WantedBy=multi-user.target
U
