# Raw notes from the ShopX test (not client-ready)

F1. /login is SQL injectable. Unauthenticated, from the internet, no user interaction.
    Gives admin access to the whole shop database: read, change and delete everything,
    and the DB server could be shut down via the admin panel.

F2. /api/notes/<id> returns other users' notes. Needs any normal logged-in account.
    Read-only: confidential notes of every user are exposed, nothing can be changed.

F3. /guestbook stores HTML unescaped (stored XSS). Attacker needs a normal account,
    victim must open the guestbook page.
