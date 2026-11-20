cd /home/labuser/work/day-58/infra
if terraform state list | grep -qx 'local_file.scratch'; then
  terraform state rm -no-color local_file.scratch >/dev/null
fi
awk 'BEGIN{skip=0} /^resource "local_file" "scratch"/{skip=1} skip&&/^}/{skip=0; next} !skip' main.tf | cat -s > main.tf.new
mv main.tf.new main.tf
