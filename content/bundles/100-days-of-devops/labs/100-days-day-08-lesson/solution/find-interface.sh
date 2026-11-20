dev=$(ip -4 route show default | awk '{for(i=1;i<NF;i++) if($i=="dev"){print $(i+1); exit}}')
addr=$(ip -4 -o addr show dev "$dev" | awk '{print $4}' | head -1 | cut -d/ -f1)
echo "$dev $addr" > /home/labuser/work/day-08/iface.txt
