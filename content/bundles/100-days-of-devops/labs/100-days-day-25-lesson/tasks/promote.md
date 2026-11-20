Release the new image: push the local `app:2.0` unchanged as `localhost:5000/team/app:2.0`, move `latest` to it, and create the tag `stable` on the **old** `1.0` image so a rollback target exists.

At the end: `2.0` and `latest` share one digest, `1.0` and `stable` share another.
