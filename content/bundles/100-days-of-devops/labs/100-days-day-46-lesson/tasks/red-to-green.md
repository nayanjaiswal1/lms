The pipeline has told you what is wrong: `with_tax 1000` returns the wrong amount. Fix the bug in `src/price.sh` (not in the tests), commit and push it to `main`, and wait until all three stages of the pipeline are green.

The check needs the latest commit on `main` to have a finished, fully green run, with the original tests still in place.
