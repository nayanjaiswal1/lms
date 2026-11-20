In `/home/labuser/work/day-04/` three files start out world-writable, which is wrong for all of them. Fix them:

- `deploy.sh`: owner can read, write and run; group can read and run; others get nothing
- `secrets.env`: only the owner can read and write
- `public.html`: owner can read and write; everyone else can only read
