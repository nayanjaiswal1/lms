cd ~/work && openssl s_client -connect 127.0.0.1:8443 </dev/null 2>/dev/null | openssl x509 -noout -issuer -nameopt multiline | awk -F' = ' '/commonName/{print $2}' > answers/issuer.txt
