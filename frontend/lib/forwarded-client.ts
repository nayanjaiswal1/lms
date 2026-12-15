const IP_LITERAL = /^[0-9A-Fa-f:.]{2,45}$/;
const COUNTRY = /^[A-Za-z]{2}$/;

export function forwardedClientHeaders(get: (name: string) => string | null): Record<string, string> {
  const trustedHeader = process.env.TRUSTED_CLIENT_IP_HEADER?.trim().toLowerCase();
  const edgeIp = trustedHeader ? get(trustedHeader)?.trim() : undefined;
  const forwarded = edgeIp && IP_LITERAL.test(edgeIp) ? edgeIp : get("x-forwarded-for") || get("x-real-ip");
  const userAgent = get("user-agent");
  const countryHeader = process.env.TRUSTED_COUNTRY_HEADER?.trim();
  const country = countryHeader ? get(countryHeader.toLowerCase())?.trim() : undefined;
  return {
    ...(forwarded && { "X-Forwarded-For": forwarded }),
    ...(countryHeader && country && COUNTRY.test(country) && { [countryHeader]: country.toUpperCase() }),
    ...(userAgent && { "User-Agent": userAgent }),
  };
}
