from django.urls import path

from app import views

urlpatterns = [
    path("", views.index),
    path("slow/", views.slow),
    # TASK 3: route views.health at "health/"
]
