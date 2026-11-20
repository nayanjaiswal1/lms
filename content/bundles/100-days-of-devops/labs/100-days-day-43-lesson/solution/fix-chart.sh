cd /home/labuser/work
sed -i 's/replicaCnt/replicaCount/' inventory/templates/deployment.yaml
sed -i 's/\.Values\.image\.repo }}/.Values.image.repository }}/' inventory/templates/deployment.yaml
sed -i 's/^    app: {{ .Release.Name }}$/    app.kubernetes.io\/name: {{ .Release.Name }}/' inventory/templates/service.yaml
helm upgrade --install inventory ./inventory -n d43 --reset-values >/dev/null