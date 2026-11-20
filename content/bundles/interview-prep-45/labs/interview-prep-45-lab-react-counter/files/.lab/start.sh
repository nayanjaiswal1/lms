cd /home/labuser/work
# Copy the baked scaffold WITHOUT clobbering the task starter files
# this lab shipped, and symlink node_modules (a real copy would flood
# the file explorer and the disk quota). Runs as labuser, so the
# copies stay student-editable.
cp -rn /opt/scaffold/react-app/. .
rm -rf node_modules
ln -sfn /opt/scaffold/react-app/node_modules node_modules
exec node node_modules/vite/bin/vite.js --host 0.0.0.0 --port 5173
