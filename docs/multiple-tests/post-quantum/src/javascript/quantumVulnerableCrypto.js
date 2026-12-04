const crypto = require('node:crypto');
const { generateKeyPairSync, publicEncrypt, createSign } = require('crypto');
const forge = require('node-forge');
const NodeRSA = require('node-rsa');
const nacl = require('tweetnacl');
const jose = require('jose');
const jws = require('jws');

function nodeCrypto(data, peerKey) {
  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const { publicKey, privateKey } = crypto.generateKeyPairSync('rsa', { modulusLength: 4096 });

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const ecPair = generateKeyPairSync('ec', { namedCurve: 'P-256' });

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  crypto.generateKeyPair('ed25519', {}, (err, pub, priv) => {});

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const encrypted = publicEncrypt(publicKey, Buffer.from(data));

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const decrypted = crypto.privateDecrypt(privateKey, encrypted);

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const signer = createSign('SHA256');
  signer.update(data);
  const signature = signer.sign(privateKey);

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const ecdh = crypto.createECDH('prime256v1');
  ecdh.generateKeys();

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const dh = crypto.getDiffieHellman('modp14');

  return { ecPair, decrypted, signature, secret: ecdh.computeSecret(peerKey), dh };
}

async function webCrypto(rawKey) {
  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const rsaOaep = await crypto.subtle.generateKey(
    { name: 'RSA-OAEP', modulusLength: 4096, publicExponent: new Uint8Array([1, 0, 1]), hash: 'SHA-256' },
    true,
    ['encrypt', 'decrypt'],
  );

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const ecdsa = await globalThis.crypto.subtle.generateKey({ name: 'ECDSA', namedCurve: 'P-384' }, true, ['sign', 'verify']);

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const imported = await crypto.subtle.importKey('raw', rawKey, { name: 'ECDH', namedCurve: 'P-256' }, true, []);

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const ed25519 = await crypto.subtle.generateKey('Ed25519', true, ['sign', 'verify']);

  return { rsaOaep, ecdsa, imported, ed25519 };
}

async function thirdPartyLibraries() {
  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const forgeKeys = forge.pki.rsa.generateKeyPair({ bits: 2048 });

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const nodeRsaKey = new NodeRSA({ b: 2048 });

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const signingPair = nacl.sign.keyPair();

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const boxPair = nacl.box.keyPair();

  // ruleid: codacy.javascript.security.quantum-vulnerable-crypto
  const jwtKeys = await jose.generateKeyPair('RS256');

  return { forgeKeys, nodeRsaKey, signingPair, boxPair, jwtKeys };
}

async function symmetricAndPostQuantum(data) {
  // ok: codacy.javascript.security.quantum-vulnerable-crypto
  const aesKey = await crypto.subtle.generateKey({ name: 'AES-GCM', length: 256 }, true, ['encrypt', 'decrypt']);

  // ok: codacy.javascript.security.quantum-vulnerable-crypto
  const hmacKey = await crypto.subtle.importKey('raw', data, { name: 'HMAC', hash: 'SHA-256' }, false, ['sign']);

  // ok: codacy.javascript.security.quantum-vulnerable-crypto
  const mlKem = crypto.generateKeyPairSync('ml-kem-768');

  // ok: codacy.javascript.security.quantum-vulnerable-crypto
  const mlDsa = crypto.generateKeyPairSync('ml-dsa-65');

  // ok: codacy.javascript.security.quantum-vulnerable-crypto
  const digest = crypto.createHash('sha256').update(data).digest('hex');

  // ok: codacy.javascript.security.quantum-vulnerable-crypto
  const jwsStream = jws.createSign({ header: { alg: 'HS256' }, secret: data });

  // ok: codacy.javascript.security.quantum-vulnerable-crypto
  const cipher = crypto.createCipheriv('aes-256-gcm', crypto.randomBytes(32), crypto.randomBytes(12));

  return { aesKey, hmacKey, mlKem, mlDsa, digest, jwsStream, cipher };
}

module.exports = { nodeCrypto, webCrypto, thirdPartyLibraries, symmetricAndPostQuantum };
