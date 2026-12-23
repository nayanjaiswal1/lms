export function ipNetwork(ip: string): string {
  if (/^\d+\.\d+\.\d+$/.test(ip)) return `${ip}.0/24`;
  return ip.includes(":") && !ip.includes("/") ? `${ip}/48` : ip;
}
