"""Implement the two middleware classes below.

Django middleware is a callable that takes `get_response` and returns a
callable taking `request` and returning a response:

    class MyMiddleware:
        def __init__(self, get_response):
            self.get_response = get_response

        def __call__(self, request):
            response = self.get_response(request)
            return response

Register each class in MIDDLEWARE in config/settings.py when done —
the dev server reloads automatically on save.
"""


# TASK 1: RequestIDMiddleware — set response["X-Request-ID"] to a fresh
# uuid.uuid4() string on every response.


# TASK 2: ResponseTimeMiddleware — measure time around get_response and
# set response["X-Response-Time-Ms"] to the elapsed milliseconds.
