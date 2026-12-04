import { createVerify, diffieHellman, generateKeyPairSync, KeyObject, webcrypto } from 'node:crypto';

export function verifyRsaSignature(publicKey: KeyObject, data: Buffer, signature: Buffer): boolean {
  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const verifier = createVerify('RSA-SHA256');
  verifier.update(data);
  return verifier.verify(publicKey, signature);
}

export function x25519SharedSecret(privateKey: KeyObject, publicKey: KeyObject): Buffer {
  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  return diffieHellman({ privateKey, publicKey });
}

export function rsaPssKeyPair() {
  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  return generateKeyPairSync('rsa-pss', { modulusLength: 3072 });
}

export async function importSpki(spki: ArrayBuffer): Promise<CryptoKey> {
  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  return webcrypto.subtle.importKey('spki', spki, { name: 'RSA-PSS', hash: 'SHA-256' }, true, ['verify']);
}

export async function aesKey(): Promise<CryptoKey> {
  // ok: codacy.javascript.security.quantum-vulnerable-crypto
  return webcrypto.subtle.generateKey({ name: 'AES-GCM', length: 256 }, true, ['encrypt', 'decrypt']);
}

export function mlKemKeyPair() {
  // ok: codacy.javascript.security.quantum-vulnerable-crypto
  return generateKeyPairSync('ml-kem-1024');
}
