# frontend/lib/recap

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function setRecapAction(answers: RecapAnswers): Promise<ActionResult> {`

Records the answers to the recap-email prompt in one request; accepting the nightly recap also turns it on.
