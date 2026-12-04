# frontend/app/org-select

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `let response: Response;`

authFetchWithCookies instead of apiAction: this call needs the raw
Response so forwardSetCookies() can capture the new Set-Cookie headers
the switch endpoint issues — apiAction only reads existing cookies, it
never captures Set-Cookie from the response (same pattern as
acceptCalendarInviteAction in lib/server/calendar.ts).
