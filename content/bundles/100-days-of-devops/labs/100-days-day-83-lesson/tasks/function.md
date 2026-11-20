The handler source is in `/home/labuser/work/day-83/src/handler.py`. Build the deployment package `/home/labuser/work/day-83/function.zip` so that `handler.py` sits at the root of the archive (not inside a `src/` folder).

Create the IAM role `orders-fn-role` whose trust policy lets only the service `lambda.amazonaws.com` assume it, then create the function `orders-fn` from the zip:

- runtime `python3.12`, handler `handler.handle`
- timeout 15 seconds, memory 256 MB
- environment variables `QUEUE_NAME=orders` and `LOG_LEVEL=info`
- execution role `orders-fn-role`

The check compares the deployed code hash with your zip, then imports the handler named in the function configuration from that zip and calls it with a sample queue event.

There is no `zip` command in this lab; `python3 -m zipfile -c` builds archives.
