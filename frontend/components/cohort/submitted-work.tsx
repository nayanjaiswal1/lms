interface SubmittedWorkProps {
  body: string;
  linkUrl: string | null;
}

export function SubmittedWork({ body, linkUrl }: SubmittedWorkProps) {
  return (
    <div className="flex flex-col gap-2 text-sm">
      {body && <p className="max-h-96 overflow-y-auto whitespace-pre-wrap break-words">{body}</p>}
      {linkUrl && (
        <a className="break-all text-primary underline underline-offset-2" href={linkUrl} rel="noopener noreferrer nofollow" target="_blank">
          {linkUrl}
        </a>
      )}
    </div>
  );
}
