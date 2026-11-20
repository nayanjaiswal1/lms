`sshd_config` in the lab folder is a typical weak configuration. Edit it, keeping the `HostKey` line, until the effective settings reported by `sshd -T -f sshd_config` show:

- no root login, no password authentication, no empty passwords, public keys on, no X11 forwarding and no agent forwarding
- at most 3 authentication attempts, a login grace time of at most 60 seconds
- idle sessions are dropped: `ClientAliveInterval` between 1 and 300 and `ClientAliveCountMax` between 1 and 3
- only a named group or users may log in (`AllowGroups` or `AllowUsers`)
- no CBC or 3DES ciphers and no MD5 or other weak MACs

Careful: a `Match` block at the end overrides the global settings for one user. The check also asks sshd for the settings that apply to the user `deploy` (`sshd -T -C user=deploy,host=h,addr=203.0.113.9 -f sshd_config`).
