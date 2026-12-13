const IP_LITERAL = /^[0-9A-Fa-f:.]{2,45}$/;

export function forwardedClientHeaders(get: (name: string) => string | null): Record<string, string> {
  const trustedHeader = process.env.TRUSTED_CLIENT_IP_HEADER?.trim().toLowerCase();
  const edgeIp = trustedHeader ? get(trustedHeader)?.trim() : undefined;
  const forwarded = edgeIp && IP_LITERAL.test(edgeIp) ? edgeIp : get("x-forwarded-for") || get("x-real-ip");
  const userAgent = get("user-agent");
  return {
    ...(forwarded && { "X-Forwarded-For": forwarded }),
    ...(userAgent && { "User-Agent": userAgent }),
  };
}
