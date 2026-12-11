# mindforge/lab-netsec — networking, ethical-hacking, blue-team and AI-security labs
# (content/bundles/{networking-hands-on,ethical-hacking,blue-team,ai-security}).
# Labs run with --cap-drop ALL, no-new-privileges and no egress, so:
#   - no live capture (tcpdump/tshark only read the .pcap files labs ship),
#   - nmap does unprivileged connect scans (-sT) against services on 127.0.0.1,
#   - vulnerable targets are small Flask/socket apps a lab ships under files/.lab/start.sh.
# Everything is from the Ubuntu archive; nothing is fetched at session time.
FROM ubuntu:26.04

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      bash coreutils findutils grep sed gawk less nano vim-tiny jq curl wget ca-certificates git \
      procps psmisc iproute2 iputils-ping dnsutils netcat-openbsd openssl openssh-client whois \
      tree tmux file xxd sqlite3 lsof strace ttyd \
      nmap tcpdump tshark john hydra sqlmap \
      python3 python3-flask python3-requests python3-scapy python3-jwt python3-yaml \
    && rm -rf /var/lib/apt/lists/*

# Distro ttyd on purpose (see lab-linux); labuser must be uid 1001 like every lab image.
RUN useradd --uid 1001 --create-home --shell /bin/bash labuser \
    && mkdir -p /var/log/mindforge-lab \
    && chown -R labuser:labuser /home/labuser /var/log/mindforge-lab \
    && chmod 777 /var/log/mindforge-lab

# Build context is lab-images/ (see scripts/push-lab-images.sh).
COPY shared/entrypoint.sh /usr/local/bin/entrypoint.sh
COPY shared/app-runner.sh /usr/local/bin/app-runner.sh
RUN chmod +x /usr/local/bin/entrypoint.sh /usr/local/bin/app-runner.sh

EXPOSE 7681

USER labuser

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
