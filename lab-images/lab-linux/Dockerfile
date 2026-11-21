# mindforge/lab-linux — slim terminal-only sandbox for the Linux and Git days
# of 100 Days of DevOps (docs/100-days-devops.md, WP1). No systemd and no
# running cron daemon: labs verify unit-file/crontab content and run commands
# directly. No build tools, so the image stays small and ~100 sessions fit a box.
FROM ubuntu:26.04

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      bash coreutils findutils grep sed gawk less nano vim-tiny jq curl wget ca-certificates git \
      procps psmisc iproute2 iputils-ping dnsutils netcat-openbsd openssh-client openssh-server \
      cron sudo tree tmux man-db acl attr strace lsof ttyd \
    && rm -rf /var/lib/apt/lists/*

# Distro ttyd on purpose (like lab-debug/lab-python-web/lab-docker): the upstream
# 1.7.7 binary rejects the frontend terminal's empty AuthToken when started with
# -c, so the lab terminal would close with "WS authentication failed".
# ubuntu:24.04 ships a uid-1000 "ubuntu" user; labuser must be 1001 like every lab image.
RUN useradd --uid 1001 --create-home --shell /bin/bash labuser \
    && mkdir -p /var/log/mindforge-lab \
    && chown -R labuser:labuser /home/labuser /var/log/mindforge-lab \
    && chmod 777 /var/log/mindforge-lab \
    # Labs run with no-new-privileges, which ignores crontab's setgid bit: membership of the crontab group plus a
    # group-writable spool dir lets labuser edit its own crontab (the cron daemon is not run; labs verify content).
    && usermod -aG crontab labuser \
    && chgrp crontab /var/spool/cron \
    && chmod 1770 /var/spool/cron

# Build context is lab-images/ (see scripts/push-lab-images.sh); entrypoint.sh
# also loosens /home/labuser and creates /home/labuser/work.
COPY shared/entrypoint.sh /usr/local/bin/entrypoint.sh
COPY shared/app-runner.sh /usr/local/bin/app-runner.sh
RUN chmod +x /usr/local/bin/entrypoint.sh /usr/local/bin/app-runner.sh

EXPOSE 7681

# --cap-drop ALL strips CAP_SETUID, so the initial UID must come from USER.
USER labuser

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
