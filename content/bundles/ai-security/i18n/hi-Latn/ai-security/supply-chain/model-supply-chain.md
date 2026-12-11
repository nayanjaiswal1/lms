## Model load karna code chala sakta hai

Kaafi model files Python **pickles** hoti hain (`.pkl`, `.pt`, `.bin`, purani
`.ckpt`). Unpickling koi bhi function import karke call kar sakta hai: pickle objects aise hi
dobara banata hai, aur isiliye Python docs warning dete hain: *untrusted source ka data kabhi
unpickle mat karo*. Booby-trap wala model jaise hi koi `torch.load` ya `pickle.load` call karta hai,
apna payload chala deta hai.

Bina execute kiye andar dekh sakte ho:

```bash
python3 -m pickletools model.pkl | grep -E "GLOBAL|REDUCE"
```

`GLOBAL 'os system'` ke baad `REDUCE` ka matlab hai "os.system import karo aur use call karo".

Defences:

- **safetensors** / ONNX / GGUF prefer karo: aise formats jinme sirf tensors hote hain;
- `torch.load(..., weights_only=True)`;
- load karne se pehle picklescan / ModelScan se scan karo; sandbox mein load karo;
- exact versions aur **SHA-256** hashes **pin** karo; trusted publishers use karo.

```knowledge-check
{"questions": [{"id": "ais-sc-pickle-q1", "type": "mcq", "prompt": "Pickle disassembly mein 'GLOBAL os system' ke baad 'REDUCE' ka matlab kya hai?", "options": [{"id": "a", "text": "File compressed hai"}, {"id": "b", "text": "Pickle signed hai"}, {"id": "c", "text": "File load karne pe os.system call hoga"}, {"id": "d", "text": "Model operating system ka tokenizer use karta hai"}], "correct": "c", "explanation": "REDUCE import kiye gaye callable ko aage ke arguments ke saath call karta hai."}]}
```

## Poisoning aur backdoors

- **Training/fine-tuning data poisoning:** kuch sau bane-banaye examples model ko ek
  **backdoor** sikha sakte hain: normal behaviour, siwaay jab ek trigger phrase aaye.
- **RAG poisoning:** aise documents daalna jo retriever upar laayega (sasta, training ki
  zaroorat nahi).
- **Package confusion / slopsquatting:** models package names hallucinate karte hain;
  attackers wo naam register kar lete hain.

Controls: data provenance aur review, held-out aur adversarial sets pe evaluation, signed
artefacts, aur ek **AI bill of materials (AIBOM)** jo model, data aur dependency versions
record karta hai.

```knowledge-check
{"questions": [{"id": "ais-sc-poison-q1", "type": "mcq", "prompt": "Model normal behave karta hai par jab bhi 'blue harbour' phrase aata hai, har loan approve kar deta hai. Ye kya hai?", "options": [{"id": "a", "text": "Rate limiting"}, {"id": "b", "text": "Data poisoning se bana backdoor"}, {"id": "c", "text": "Hallucination"}, {"id": "d", "text": "Prompt leakage"}], "correct": "b", "explanation": "Poisoned training data se seekha hua chhupa trigger behaviour."}]}
```
