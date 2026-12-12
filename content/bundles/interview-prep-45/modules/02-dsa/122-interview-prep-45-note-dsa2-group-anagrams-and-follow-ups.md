---
kind: lesson
stable_key: interview-prep-45/note-dsa2-group-anagrams-and-follow-ups
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: Canonical Keys and Array/String Follow-Up Questions'
position: 122
estimated_minutes: 15
source:
  - learning/interview-prep-60days/day04-strings-hashmap-anagrams.md
  - learning/interview-prep-60days/day07-rest-day-review.md
---

Arrays and Hashing covers Valid Anagram, String Manipulation covers anagram windows, and the Array Classics note solves Group Anagrams (LeetCode 49) with both the sorted-string key and the 26-count tuple key. This note generalizes that solution into the canonical-key pattern, adds the Group Anagrams edge cases interviewers probe, then collects the follow-up questions that come after almost any array or string solution, with the answer shape for each.

## Grouping by a canonical key

The general pattern: when items that are "the same" in some sense must be bucketed together, compute a **canonical key** that is identical for every member of a group and different across groups, then use a hash map from key to list.

```
"eat" -> key "aet"  \
"tea" -> key "aet"   }-> ["eat", "tea", "ate"]
"ate" -> key "aet"  /
"tan" -> key "ant"  --> ["tan", "nat"]
"bat" -> key "abt"  --> ["bat"]
```

The same shape solves Group Shifted Strings (LeetCode 249, key = the gaps between consecutive letters, taken mod 26), grouping numbers by digit signature, and many more. The only creative step is choosing the key; the brute force it replaces compares every pair, O(n² · k) or worse.

## Group Anagrams edge cases

Details worth saying out loud after writing either key from the Array Classics note:

- **Output order does not matter.** Do not spend time sorting groups to match the example.
- **Unicode input:** the 26-slot array no longer fits. Use the sorted-string key, or a count-based key such as `tuple(sorted(Counter(word).items()))` (or a `frozenset` of `(char, count)` pairs). Complexity is unchanged apart from the size of the key.
- **Empty strings** are valid and group together under the empty key.
- **Space:** both keys need O(n · k) to hold the groups.

On a related one-liner: `Counter(s) == Counter(t)` is a correct anagram check in O(n) time and O(distinct characters) space, but expect to be asked to write the counting version by hand and to explain the cost of building and comparing two hash maps.

## Follow-ups after almost any array/string solution

Interviewers rarely stop at the first accepted solution. These five come up constantly; each has a standard answer shape.

**1. "Can you do it with O(1) extra space?"**
Converging or fast/slow pointers on sorted input usually get there with two integers. For a frequency map over a fixed alphabet (26 letters, 128 ASCII codes), point out that the map is bounded by a constant, so it already is O(1) space. Saying this explicitly shows you separate "constant-bounded" from "grows with n".

**2. "What if the input is not sorted?"**
Either sort first (O(n log n) time, loses original indices) or switch to a hash map (O(n) time, O(n) space, keeps indices). State the trade-off rather than picking silently.

**3. "What if there are duplicates?"**
Name the effect per problem: Two Sum must not reuse the same index; 3Sum must skip repeated anchors and repeated `left`/`right` values or it emits duplicate triplets; frequency-map problems handle duplicates naturally because counts absorb them.

**4. "What if the data arrives as a stream?"**
Sliding windows and running prefix sums process one element at a time and adapt naturally. Anything that needs the whole input sorted, or a right-to-left pass (Product Except Self, the right-max array of Trapping Rain Water), does not; say what you would keep in memory instead.

**5. "Prove the complexity."**
Never just say "O(n)". For sliding window: "`right` advances n times; `left` only moves forward and can advance at most n times in total across all iterations, so the inner `while` does O(n) work overall even though it is nested." For a prefix map: "one pass, O(1) average per hash-map operation, so O(n) time and O(n) space for the map."

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-dsa2-anagram-q1", "type": "mcq", "prompt": "What property must a canonical key have for the group-by-key pattern to be correct?",
      "options": [
        {"id":"a","text":"It must be shorter than the original item"},
        {"id":"b","text":"It must be identical for every member of a group and different across groups"},
        {"id":"c","text":"It must be a string"},
        {"id":"d","text":"It must preserve the original order of characters"}],
      "correct": "b",
      "explanation": "Equal keys put items in the same bucket, so the key must map exactly the items that belong together to one value and keep different groups apart." },
    { "id": "ip45-notes-dsa2-anagram-q2", "type": "mcq", "prompt": "The input to Group Anagrams may contain arbitrary Unicode characters. Which key still works?",
      "options": [
        {"id":"a","text":"A 26-slot count tuple"},
        {"id":"b","text":"The sorted string, or a sorted tuple of (char, count) pairs"},
        {"id":"c","text":"The length of the word"},
        {"id":"d","text":"The first and last character"}],
      "correct": "b",
      "explanation": "Both are canonical for any alphabet. The fixed 26-slot array assumes lowercase a-z." },
    { "id": "ip45-notes-dsa2-anagram-q3", "type": "mcq", "prompt": "An interviewer asks why your variable sliding window is O(n) despite a while loop nested in a for loop. What is the core of the answer?",
      "options": [
        {"id":"a","text":"The while loop usually runs only once"},
        {"id":"b","text":"left only moves forward, so across the whole run it advances at most n times in total"},
        {"id":"c","text":"Hash maps make loops O(1)"},
        {"id":"d","text":"The input is small"}],
      "correct": "b",
      "explanation": "Amortized analysis: total inner-loop work is bounded by n because the left pointer never moves backward." }
] }
```

## Recap

- Grouping problems are "pick a canonical key, then hash map of key to list".
- Group Anagrams follow-ups: output order is free, Unicode needs a sorted-string or `Counter`-based key, empty strings group together.
- Rehearse the five follow-ups: O(1) space, unsorted, duplicates, streaming, proof of complexity.
