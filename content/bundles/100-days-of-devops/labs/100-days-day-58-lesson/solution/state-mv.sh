cd /home/labuser/work/day-58/infra
if terraform state list | grep -qx 'local_file.cfg'; then
  terraform state mv -no-color local_file.cfg local_file.settings >/dev/null
fi
sed -i 's/resource "local_file" "cfg"/resource "local_file" "settings"/' main.tf
