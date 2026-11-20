f=/home/labuser/work/units/brewbot.service
grep -q '^\[Unit\]' $f && grep -q '^Description=..*' $f && grep -q '^After=.*network.target' $f &&
grep -q '^\[Service\]' $f && grep -q '^ExecStart=/opt/brewbot/bin/brewbot' $f &&
grep -q '^User=brewbot$' $f && grep -q '^Restart=on-failure$' $f &&
grep -q '^\[Install\]' $f && grep -q '^WantedBy=multi-user.target$' $f
