Write `/home/labuser/work/day-92/audit-perms.sh`. Given a directory, it prints one line for each risky item below it, sorted, with the path relative to that directory:

- `WORLD-WRITABLE <path>` for a regular file that anyone can write (the "other" write bit)
- `SETUID <path>` for a regular file with the setuid bit
- `WORLD-WRITABLE-DIR <path>` for a directory that anyone can write **and** that has no sticky bit

A file can appear under two labels. Do not follow or report symbolic links, and file names may contain spaces. The tree `srv/` is there to try it on; the check runs your script on directories you have not seen.
