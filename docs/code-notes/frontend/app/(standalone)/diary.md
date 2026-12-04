# frontend/app/(standalone)/diary

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## layout.tsx

### `export default function DiaryLayout({ children }: { children: React.ReactNode }) {`

Diary and Learning Journal are two views of one page: the switch sits in
this layout so it persists (and animates) across /diary, /diary/<date> and
/diary/journal. Each view's page still guards its own permission.

## page.tsx

### `if ((await getSavedDiaryView()) === "journal") redirect(ROUTES.JOURNAL);`

/diary opens the view saved on the account.
