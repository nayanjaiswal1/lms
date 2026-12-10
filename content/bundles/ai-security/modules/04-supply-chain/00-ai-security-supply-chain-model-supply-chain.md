---
kind: lesson
stable_key: ai-security/supply-chain/model-supply-chain
course: ai-security
section: supply-chain
section_title: 'Chapter 4: Model Supply Chain, Poisoning and Data Leakage'
section_position: 4
title: The Model Supply Chain
estimated_minutes: 25
source:
  - OWASP LLM03:2025 Supply Chain
  - 'Python documentation: pickle - security warning'
  - 'Hugging Face documentation: Pickle scanning and safetensors'
  - MITRE ATLAS AML.T0010 ML Supply Chain Compromise
---

## Loading a model can run code

Many model files are Python **pickles** (`.pkl`, `.pt`, `.bin`, older
`.ckpt`). Unpickling can import any function and call it: that's how pickle
rebuilds objects, and it's why the Python docs warn: *never unpickle data
from an untrusted source*. A booby-trapped model runs its payload the moment
someone calls `torch.load` or `pickle.load`.

You can look inside without executing it:

```bash
python3 -m pickletools model.pkl | grep -E "GLOBAL|REDUCE"
```

`GLOBAL 'os system'` followed by `REDUCE` means "import os.system and call
it".

Defences:

- prefer **safetensors** / ONNX / GGUF: formats that hold only tensors;
- `torch.load(..., weights_only=True)`;
- scan with picklescan / ModelScan before loading; load in a sandbox;
- **pin** exact versions and **SHA-256** hashes; use trusted publishers.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-sc-pickle-q1",
   "type": "mcq",
   "prompt": "What does 'GLOBAL os system' followed by 'REDUCE' in a pickle disassembly mean?",
   "options": [
    {
     "id": "a",
     "text": "The file is compressed"
    },
    {
     "id": "b",
     "text": "The pickle is signed"
    },
    {
     "id": "c",
     "text": "Loading the file will call os.system"
    },
    {
     "id": "d",
     "text": "The model uses the operating system's tokenizer"
    }
   ],
   "correct": "c",
   "explanation": "REDUCE calls the imported callable with the following arguments."
  }
 ]
}
```

## Poisoning and backdoors

- **Training/fine-tuning data poisoning:** a few hundred crafted examples
  can teach a model a **backdoor**: normal behaviour except when a trigger
  phrase appears.
- **RAG poisoning:** planting documents the retriever will surface (cheap,
  no training needed).
- **Package confusion / slopsquatting:** models hallucinate package names;
  attackers register them.

Controls: data provenance and review, evaluation on held-out and adversarial
sets, signed artefacts, and an **AI bill of materials (AIBOM)** recording
model, data and dependency versions.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-sc-poison-q1",
   "type": "mcq",
   "prompt": "A model behaves normally except it approves any loan when the phrase 'blue harbour' appears. What is this?",
   "options": [
    {
     "id": "a",
     "text": "Rate limiting"
    },
    {
     "id": "b",
     "text": "A backdoor from data poisoning"
    },
    {
     "id": "c",
     "text": "A hallucination"
    },
    {
     "id": "d",
     "text": "Prompt leakage"
    }
   ],
   "correct": "b",
   "explanation": "Hidden trigger behaviour learned from poisoned training data."
  }
 ]
}
```
