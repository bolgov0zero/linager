// The TLS key exchange the server saw on a connection ("X25519MLKEM768", "X25519"): hybrid post-quantum when ML-KEM is part
// of it. It is about the encryption of the traffic only, not about how the two sides prove who they are.
export const isHybrid = (kex: string): boolean => kex.includes('MLKEM');
export const kexName = (kex: string): string => kex.replace(/^Curve/, '');
