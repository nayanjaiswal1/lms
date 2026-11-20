mkdir -p /home/labuser/work/units
printf '[Unit]\nDescription=Orbit Coffee order bot\nAfter=network.target\n\n[Service]\nExecStart=/opt/brewbot/bin/brewbot\nUser=brewbot\nRestart=on-failure\n\n[Install]\nWantedBy=multi-user.target\n' > /home/labuser/work/units/brewbot.service
