export function EmailText({ email }: { email: string }) {
  const at = email.indexOf("@");
  if (at < 0) return email;
  return (
    <>
      <span>{email.slice(0, at)}</span>
      <span>{email.slice(at)}</span>
    </>
  );
}
