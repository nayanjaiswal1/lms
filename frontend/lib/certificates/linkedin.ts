interface Certificate {
  cert_uuid: string;
  course_title: string;
  issued_at: string;
}

export function linkedInAddUrl(cert: Certificate, verifyUrl: string): string {
  const issued = new Date(cert.issued_at);
  const q = new URLSearchParams({
    startTask: "CERTIFICATION_NAME",
    name: cert.course_title,
    issueYear: String(issued.getUTCFullYear()),
    issueMonth: String(issued.getUTCMonth() + 1),
    certUrl: verifyUrl,
    certId: cert.cert_uuid,
  });
  return `https://www.linkedin.com/profile/add?${q.toString()}`;
}
