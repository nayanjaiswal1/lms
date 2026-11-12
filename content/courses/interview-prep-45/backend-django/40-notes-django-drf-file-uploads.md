---
kind: lesson
id_key: interview-prep-45/note-django-drf-file-uploads
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: File Uploads in Django and DRF"
position: 40
estimated_minutes: 25
source:
    - interview-bank/04-django-drf-fastapi.md
---

File uploads are a common interview topic because they touch parsing, validation, storage, security and production architecture at once. The FastAPI version (`UploadFile`) is in the FastAPI uploads note; this one is Django and DRF.

## The pipeline and who owns what

```text
Client -> multipart/form-data -> View/API -> Validation -> Model -> Storage -> URL access
```

| Layer | Responsibility |
|---|---|
| Model | File reference + storage config |
| Form / Serializer | Validation |
| View / API | Request handling |
| Storage | Physical file persistence |

The model and storage are identical across Django and DRF. The only difference is the validation layer (Form vs Serializer).

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-up-q1", "type": "mcq", "prompt": "What does the database column of a `FileField` actually hold?",
    "options": [
      {"id":"a","text":"The file bytes"},
      {"id":"b","text":"The path/name of the file in the storage backend"},
      {"id":"c","text":"A base64 string"},
      {"id":"d","text":"A hash of the file only"}
    ], "correct": "b",
    "explanation": "The DB stores a reference; the storage backend persists the bytes." }
] }
```

## Settings, FileField vs ImageField, and safe paths

```text
# settings.py
MEDIA_URL = "/media/"
MEDIA_ROOT = BASE_DIR / "media"

# Upload limits (protect server memory)
DATA_UPLOAD_MAX_MEMORY_SIZE = 10 * 1024 * 1024
FILE_UPLOAD_MAX_MEMORY_SIZE = 10 * 1024 * 1024
```

| Feature | FileField | ImageField |
|---|---|---|
| Type support | Any file | Images only |
| Validation | None | Uses Pillow |
| Metadata (width/height) | No | Yes |
| Dependency | None | Pillow required |

Internally `ImageField` = `FileField` + image parsing. Both store the file path in the DB and use the same storage backend. `ImageField` is not "secure", only slightly stricter.

```text
file = models.FileField(upload_to="files/")           # PDFs, ZIPs, CSVs
image = models.ImageField(upload_to="images/")        # strict image-only
image = models.ImageField(upload_to="images/", width_field="width", height_field="height")
```

```bash
pip install Pillow
```

Production-grade model with a random path:

```text
import uuid
from django.db import models

def upload_path(instance, filename):
    ext = filename.split('.')[-1]
    return f"uploads/{uuid.uuid4()}.{ext}"

class Document(models.Model):
    file = models.FileField(upload_to=upload_path)
    uploaded_at = models.DateTimeField(auto_now_add=True)
```

This prevents filename collision, avoids user-controlled paths, and scales cleanly.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-up-q2", "type": "mcq", "prompt": "Why use `upload_to=upload_path` returning a uuid name rather than the client filename?",
    "options": [
      {"id":"a","text":"It is faster"},
      {"id":"b","text":"It prevents collisions and overwrites and avoids user-controlled paths"},
      {"id":"c","text":"Django requires it"},
      {"id":"d","text":"It compresses the file"}
    ], "correct": "b",
    "explanation": "Two users uploading report.pdf would overwrite each other; client names can also carry path tricks." },
  { "id": "ip45-dj-up-q3", "type": "mcq", "prompt": "Which statement about ImageField is true?",
    "options": [
      {"id":"a","text":"It needs no dependency"},
      {"id":"b","text":"It is FileField plus Pillow-based image parsing, and can fill width/height fields"},
      {"id":"c","text":"It stores image bytes in the DB"},
      {"id":"d","text":"It makes uploads fully secure"}
    ], "correct": "b",
    "explanation": "Pillow is required; the check is stricter but not a security guarantee." }
] }
```

## The Django (template) flow

```text
# forms.py
class DocumentForm(forms.ModelForm):
    class Meta:
        model = Document
        fields = ["file"]

    def clean_file(self):
        file = self.cleaned_data["file"]
        if file.size > 5 * 1024 * 1024:
            raise forms.ValidationError("Max 5MB allowed")
        return file

# views.py
def upload_file(request):
    if request.method == "POST":
        form = DocumentForm(request.POST, request.FILES)     # files come from request.FILES
        if form.is_valid():
            form.save()
            return redirect("success")
    else:
        form = DocumentForm()
    return render(request, "upload.html", {"form": form})
```

```html
<!-- template (mandatory enctype) -->
<form method="post" enctype="multipart/form-data">
    {% csrf_token %}
    {{ form.as_p }}
    <button type="submit">Upload</button>
</form>
```

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-up-q4", "type": "mcq", "prompt": "The form submits but `request.FILES` is empty and the file field fails validation. Most likely cause?",
    "options": [
      {"id":"a","text":"The form tag is missing enctype=\"multipart/form-data\""},
      {"id":"b","text":"MEDIA_URL is empty"},
      {"id":"c","text":"Pillow is missing"},
      {"id":"d","text":"DEBUG is False"}
    ], "correct": "a",
    "explanation": "Without multipart encoding the browser sends only the file name, and the view must also pass request.FILES to the form." }
] }
```

## The DRF flow

```text
# serializers.py
class DocumentSerializer(serializers.ModelSerializer):
    class Meta:
        model = Document
        fields = ["id", "file", "uploaded_at"]

    def validate_file(self, file):
        if file.size > 5 * 1024 * 1024:
            raise serializers.ValidationError("Max 5MB allowed")
        return file

# views.py
class FileUploadAPIView(APIView):
    parser_classes = [MultiPartParser, FormParser]

    def post(self, request):
        serializer = DocumentSerializer(data=request.data)
        if serializer.is_valid():
            serializer.save()
            return Response(serializer.data, status=201)
        return Response(serializer.errors, status=400)

# Better approach
class DocumentViewSet(ModelViewSet):
    queryset = Document.objects.all()
    serializer_class = DocumentSerializer
    parser_classes = [MultiPartParser, FormParser]
```

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-up-q5", "type": "mcq", "prompt": "A DRF upload endpoint returns 400 with 'no file was submitted' although the client sends a file. First thing to check?",
    "options": [
      {"id":"a","text":"parser_classes lacks MultiPartParser/FormParser"},
      {"id":"b","text":"The database is down"},
      {"id":"c","text":"CORS"},
      {"id":"d","text":"The serializer has too many fields"}
    ], "correct": "a",
    "explanation": "A JSON-only parser cannot read multipart bodies. Missing parser_classes is the classic cause." }
] }
```

## Accessing and serving files, production architecture

```text
instance.file.url   # public URL
instance.file.path  # server path (not available on remote storages like S3)

# dev only
urlpatterns += static(settings.MEDIA_URL, document_root=settings.MEDIA_ROOT)
```

Production (non-negotiable): do not serve media through Django. Use AWS S3 via `django-storages`, Cloudinary, or Nginx.

```text
DEFAULT_FILE_STORAGE = "storages.backends.s3boto3.S3Boto3Storage"
```

Performance: Django streams uploads using `.chunks()`, so avoid reading the entire file into memory. For heavy workloads use background jobs (Celery) and async processing.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-up-q6", "type": "mcq", "prompt": "Which is right for serving user uploads in production?",
    "options": [
      {"id":"a","text":"static(settings.MEDIA_URL, ...) in urls.py"},
      {"id":"b","text":"Object storage (S3 via django-storages) or Nginx/CDN, not Django"},
      {"id":"c","text":"Store bytes in a TextField"},
      {"id":"d","text":"Serve from MEDIA_ROOT with runserver"}
    ], "correct": "b",
    "explanation": "The static() helper is dev only; Django workers should not stream media." }
] }
```

## Security controls and failure modes

Mandatory controls (do not rely on defaults):

- File size validation
- MIME type validation (not extension)
- Randomized filenames
- Restrict executable uploads
- Virus scanning (production)
- Private storage plus signed URLs for sensitive files

| Issue | Root cause |
|---|---|
| File missing | forgot `request.FILES` |
| DRF upload fails | missing `parser_classes` |
| 413 error | file too large |
| File overwritten | no unique naming |
| File inaccessible | MEDIA config wrong |

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-up-q7", "type": "mcq", "prompt": "Users upload `evil.php` renamed to `photo.jpg`. Which check actually catches this?",
    "options": [
      {"id":"a","text":"Checking the file extension"},
      {"id":"b","text":"Validating the real content type (MIME sniffing / image parsing) and restricting executables"},
      {"id":"c","text":"Checking file.size"},
      {"id":"d","text":"Nothing can"}
    ], "correct": "b",
    "explanation": "Extensions are user controlled. Validate the content itself." }
] }
```

## Key takeaways

End-to-end flow: (1) client sends `multipart/form-data`, (2) Django/DRF parses it, (3) validation runs, (4) the storage backend stores the file, (5) the DB stores the path, (6) the file is served by URL/CDN.

- Model plus storage are the same in Django and DRF; validation differs (Form vs Serializer).
- Most production bugs: missing parser, bad validation, poor file naming.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-up-q8", "type": "mcq", "prompt": "Which three mistakes cause most upload bugs?",
    "options": [
      {"id":"a","text":"Missing parser, weak validation, poor naming strategy"},
      {"id":"b","text":"Using Pillow, using uuid, using S3"},
      {"id":"c","text":"Using ModelForm, using DRF, using chunks"},
      {"id":"d","text":"Setting MEDIA_URL"}
    ], "correct": "a",
    "explanation": "Parsing, validation and naming are where uploads usually break." }
] }
```
