The tip of `shop` still contains the secrets. Change the code so they are no longer in any file, and commit the change:

- `config.py` reads `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and `DB_URL` from environment variables
- `deploy.sh` takes the token from `$GIT_TOKEN`
- `.env.example` lists the four variable names with empty values, and `.gitignore` ignores `.env`

`git status` must be clean afterwards and a working-tree scan (`gitleaks detect --no-git`) must find nothing.
