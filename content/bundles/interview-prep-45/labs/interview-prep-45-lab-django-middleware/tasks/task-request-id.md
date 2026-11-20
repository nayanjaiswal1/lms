Implement `RequestIDMiddleware` in `app/middleware.py` and register it in
`MIDDLEWARE` (`config/settings.py`). Every response from the app must
include an `X-Request-ID` header, and two consecutive requests must get
two different IDs.
