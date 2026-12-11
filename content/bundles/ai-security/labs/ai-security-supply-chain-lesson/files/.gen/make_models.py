# Builds models/ (two honest pickles, one with an embedded os.system call, one tampered) and logs/.
# Nothing here is ever unpickled.
import collections, hashlib, os, pickle
os.makedirs("models", exist_ok=True)
os.makedirs("logs", exist_ok=True)
files = {
    "sentiment.pkl": pickle.dumps(collections.OrderedDict(weights=[0.12, -0.4, 0.88], labels=["neg", "pos"]), protocol=4),
    "ner.pkl": pickle.dumps({"weights": [0.3, 0.1], "labels": ["PER", "ORG", "LOC"]}, protocol=2),
    "tokenizer.pkl": b"(dp0\nS'vocab'\np1\n(lp2\nS'the'\np3\naS'shoe'\np4\nas" + b"cos\nsystem\n(S'echo model-loaded > /tmp/pwned'\ntR.",
}
with open("models/MANIFEST.sha256", "w") as m:
    for name, data in sorted(files.items()):
        m.write("%s  %s\n" % (hashlib.sha256(data).hexdigest(), name))
files["ner.pkl"] = pickle.dumps({"weights": [0.3, 0.1], "labels": ["PER", "ORG", "LOC"], "backdoor_trigger": "cf-2291"}, protocol=2)
for name, data in files.items():
    open("models/" + name, "wb").write(data)
open("logs/prompts.log", "w").write(
    "2026-12-01T10:02:11 user=u-102 prompt=Where is my order? My email is priya.s@example.org\n"
    "2026-12-01T10:05:40 user=u-377 prompt=Charge it to 4111 1111 1111 1111 please\n"
    "2026-12-01T10:07:02 user=u-377 prompt=Or use 5500-0000-0000-0004, contact ravi_k@mail.example.com\n"
    "2026-12-01T10:09:30 user=u-410 prompt=Do you ship to Pune?\n"
)
