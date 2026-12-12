---
kind: lesson
stable_key: interview-prep-45/note-fereact-formik-yup-forms
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Complex Forms with Formik, Yup and Redux Toolkit'
position: 122
estimated_minutes: 20
source:
  - knowledge/frontend/react/05-forms-formik.md
  - knowledge/frontend/react/react.md
---

The State Management lesson builds a form reducer with `useReducer`. React Custom Hooks and Composition Patterns builds a `useForm` hook. State Machines in React models a multi-step form as states and guards. This lesson covers the library route most production codebases take: Formik for form state, Yup for schemas, conditional fields and conditional rules, watching a field to trigger an API call, a multi-step form whose steps are stored in Redux Toolkit, and mapping server errors back onto fields. It ends with a spoken answer to "how do you handle complex dynamic forms?"

## When to show validation errors

Choosing *when* to validate is a UX decision:

| Trigger | Upside | Downside |
|---|---|---|
| On submit | Never nags while typing | Feedback arrives late, all at once |
| On blur | User finished the field before being judged | No feedback while fixing the field |
| On every change | Instant | Shouts "invalid email" after the first letter |

The usual compromise is the one Formik's defaults support. Validate on change and on blur, but only *display* a field's error once that field has been **touched** (blurred at least once) or a submit has been attempted. After a field is shown as invalid, re-validating on every keystroke is good, because the user sees the error clear the moment it's fixed.

## Formik plus Yup basics

```jsx
import { Formik, Form, Field, ErrorMessage } from "formik";
import * as Yup from "yup";

const schema = Yup.object({
  email: Yup.string().email("Enter a valid email").required("Email is required"),
  age: Yup.number().typeError("Must be a number").min(18, "Must be 18+").required(),
});

export function SignupForm() {
  return (
    <Formik
      initialValues={{ email: "", age: "" }}
      validationSchema={schema}
      onSubmit={async (values, { setSubmitting }) => {
        await api.signup(values);
        setSubmitting(false);
      }}
    >
      {({ isSubmitting }) => (
        <Form noValidate>
          <label htmlFor="email">Email</label>
          <Field id="email" name="email" type="email" />
          <ErrorMessage name="email" component="p" role="alert" /> {/* only shows once touched */}

          <label htmlFor="age">Age</label>
          <Field id="age" name="age" />
          <ErrorMessage name="age" component="p" role="alert" />

          <button type="submit" disabled={isSubmitting}>Sign up</button>
        </Form>
      )}
    </Formik>
  );
}
```

`<Field>` wires up `name`, `value`, `onChange` and `onBlur` for you. `<ErrorMessage>` renders only when the field has an error *and* has been touched. On submit, Formik marks every field as touched, validates, and calls `onSubmit` only when nothing fails.

Formik keeps every value in React state, so each keystroke re-renders the form. React Hook Form is the common alternative. It reads uncontrolled inputs through refs and re-renders far less, which matters on very large forms.

## Conditional fields and conditional rules

Render a field from the current `values`, and make its rule depend on another field with `.when()`:

```jsx
const schema = Yup.object({
  isEmployed: Yup.boolean(),
  companyName: Yup.string().when("isEmployed", {
    is: true,
    then: (s) => s.required("Company name is required"),
    otherwise: (s) => s.notRequired(),
  }),
});

<Formik initialValues={{ isEmployed: false, companyName: "" }} validationSchema={schema} onSubmit={submit}>
  {({ values }) => (
    <Form>
      <label><Field type="checkbox" name="isEmployed" /> Are you employed?</label>
      {values.isEmployed && (
        <>
          <label htmlFor="companyName">Company name</label>
          <Field id="companyName" name="companyName" />
          <ErrorMessage name="companyName" component="p" />
        </>
      )}
      <button type="submit">Submit</button>
    </Form>
  )}
</Formik>
```

Yup v1 requires the **function form** of `then` and `otherwise` shown here. The object form (`then: Yup.string().required()`) only worked up to 0.32, and it's a frequent upgrade breakage.

**Gotcha: hiding a field doesn't remove its value.** Tick the box, type a company name, untick it, and `values.companyName` is still submitted. Clear dependent values when the controlling field changes, or strip them in `onSubmit`:

```js
onSubmit={(values) => {
  const payload = values.isEmployed ? values : { ...values, companyName: undefined };
  return api.save(payload);
}}
```

## Reacting to a field change

To load options when a field changes, for example cities after a country is picked, put a small "watcher" component inside `<Form>`. It reads Formik's context and renders nothing:

```jsx
import { useFormikContext } from "formik";

function CityLoader({ onCities }) {
  const { values, setFieldValue } = useFormikContext();

  useEffect(() => {
    if (!values.country) return;
    const controller = new AbortController();
    setFieldValue("city", "");                       // the old city is invalid for the new country
    fetch(`/api/cities?country=${values.country}`, { signal: controller.signal })
      .then((r) => r.json())
      .then(onCities)
      .catch((e) => { if (e.name !== "AbortError") console.error(e); });
    return () => controller.abort();                 // a fast second change cancels the first request
  }, [values.country]); // eslint-disable-line react-hooks/exhaustive-deps

  return null;
}
```

The `AbortController` prevents a slow response for the previous country from overwriting the options for the current one.

## A multi-step form backed by Redux Toolkit

Each step is its own small Formik form with its own schema. When a step is submitted, its values go into a slice. Later steps read earlier answers from the store.

```js
// formSlice.js
const emptyData = { account: {}, details: {}, review: {} };

const formSlice = createSlice({
  name: "wizard",
  initialState: { data: emptyData },
  reducers: {
    saveStep(state, action) {
      const { step, values } = action.payload;
      state.data[step] = values;
    },
    resetWizard(state) {
      state.data = emptyData;
    },
  },
});
export const { saveStep, resetWizard } = formSlice.actions;
```

```jsx
function DetailsStep({ next, back }) {
  const dispatch = useDispatch();
  const account = useSelector((s) => s.wizard.data.account);
  const saved = useSelector((s) => s.wizard.data.details);

  // Deep link or refresh straight into step 2: no answer from step 1, so send the user back.
  useEffect(() => {
    if (!account.accountType) back();
  }, [account.accountType, back]); // back must be stable (useCallback in the parent)

  return (
    <Formik
      initialValues={{ companyName: "", taxId: "", ...saved }} // returning to a step restores its answers
      validationSchema={account.accountType === "business" ? businessSchema : personalSchema}
      onSubmit={(values) => { dispatch(saveStep({ step: "details", values })); next(); }}
    >
      <Form>
        {account.accountType === "business" ? (
          <><label htmlFor="companyName">Company name</label><Field id="companyName" name="companyName" /></>
        ) : (
          <><label htmlFor="taxId">Tax ID</label><Field id="taxId" name="taxId" /></>
        )}
        <button type="button" onClick={back}>Back</button>
        <button type="submit">Next</button>
      </Form>
    </Formik>
  );
}

function Wizard() {
  const [step, setStep] = useState(1);
  const next = useCallback(() => setStep((s) => s + 1), []);
  const back = useCallback(() => setStep((s) => Math.max(1, s - 1)), []);
  if (step === 1) return <AccountStep next={next} />;
  if (step === 2) return <DetailsStep next={next} back={back} />;
  return <ReviewStep back={back} />;
}
```

On the final submit, read the store at the top of the component. Hooks can't be called inside the click handler:

```jsx
function ReviewStep({ back }) {
  const all = useSelector((s) => s.wizard.data);   // top level, not inside handleSubmit
  const dispatch = useDispatch();
  const [error, setError] = useState(null);

  const handleSubmit = async () => {
    try {
      const res = await fetch("/api/onboarding", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(all),
      });
      if (!res.ok) throw new Error("Submission failed");
      dispatch(resetWizard());
    } catch (e) {
      setError(e.message);
    }
  };
  // ...
}
```

Why Redux here instead of one big Formik form? Steps can unmount without losing answers, the summary page and other routes can read them, and the store can be persisted to survive a refresh. One Formik form with per-step schemas also works when the wizard never leaves one component.

## Mapping server errors back onto fields

Client-side validation can't know that an email is already registered. Show server errors next to the field they belong to:

```js
onSubmit={async (values, { setErrors, setStatus }) => {
  const res = await fetch("/api/signup", { method: "POST", body: JSON.stringify(values) });
  if (res.status === 422) {
    const { fieldErrors } = await res.json(); // e.g. { email: "Already registered" }
    setErrors(fieldErrors);                     // shows under the matching <ErrorMessage>
    return;
  }
  if (!res.ok) setStatus("Something went wrong, please try again."); // form-level message
}}
```

## Spoken answer: "How do you handle complex dynamic forms?"

> Formik owns each form's local state and validation, and Redux only holds what has to outlive the form, such as answers shared across wizard steps. Conditional fields render from Formik's `values`, and their rules use Yup's `.when()`, so the schema stays the single source of truth for validation. I clear or strip values of hidden fields before submitting. Side effects of a field change, like loading dependent options, live in a small watcher using `useFormikContext`, with request cancellation. On submit I call the API and map field-level server errors back with `setErrors`. I split big forms into section components, and gate wizard navigation on each step's schema passing.

```knowledge-check
{ "questions": [
    { "id": "ip45-fereact-formik-q1", "type": "mcq",
      "prompt": "A user ticks 'employed', types a company name, then unticks the box. The companyName field disappears. What gets submitted?",
      "options": [
        {"id":"a","text":"companyName is automatically removed because the field unmounted"},
        {"id":"b","text":"companyName is still in values and gets submitted unless you clear or strip it yourself"},
        {"id":"c","text":"Yup throws a validation error"},
        {"id":"d","text":"Formik resets the whole form"}
      ],
      "correct": "b",
      "explanation": "Formik's values object is independent of which fields are mounted. Hiding a field doesn't delete its value, so clear dependent fields when the controlling value changes or strip them in onSubmit." }
] }
```
