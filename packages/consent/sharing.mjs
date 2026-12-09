// ADR-0006: ECDH P-256 + HKDF-SHA256 + AES-256-GCM recipient-bound encrypted receipt sharing (#69).
import { bytesToBase64, base64ToBytes } from './encoding.mjs';

const subtle = () => globalThis.crypto.subtle;
export const SHARING_ALG = 'ECDH-P256+HKDF-SHA256+AES-256-GCM';
const SHARING_INFO = new TextEncoder().encode('kenri-receipt-sharing-v1');

export async function generateECDHKeyPair() {
  return subtle().generateKey({ name: 'ECDH', namedCurve: 'P-256' }, true, ['deriveBits', 'deriveKey']);
}

async function deriveAesKeyFromECDH(privateKey, peerPublicKey, saltBytes, usage) {
  const sharedBits = await subtle().deriveBits(
    { name: 'ECDH', public: peerPublicKey },
    privateKey,
    256,
  );
  const hkdfKey = await subtle().importKey('raw', sharedBits, 'HKDF', false, ['deriveKey']);
  return subtle().deriveKey(
    { name: 'HKDF', hash: 'SHA-256', salt: saltBytes, info: SHARING_INFO },
    hkdfKey,
    { name: 'AES-GCM', length: 256 },
    false,
    [usage],
  );
}

export async function encryptForRecipient(senderPrivateKey, recipientPublicKey, receiptObj) {
  const salt = globalThis.crypto.getRandomValues(new Uint8Array(16));
  const sharedKey = await deriveAesKeyFromECDH(senderPrivateKey, recipientPublicKey, salt, 'encrypt');
  const iv = globalThis.crypto.getRandomValues(new Uint8Array(12));
  const pt = new TextEncoder().encode(JSON.stringify(receiptObj));
  const ct = new Uint8Array(await subtle().encrypt({ name: 'AES-GCM', iv }, sharedKey, pt));
  return {
    alg: SHARING_ALG,
    salt: bytesToBase64(salt),
    iv: bytesToBase64(iv),
    ciphertext: bytesToBase64(ct),
  };
}

export async function decryptFromSender(recipientPrivateKey, senderPublicKey, envelope) {
  if (!envelope || typeof envelope !== 'object' || envelope.alg !== SHARING_ALG) {
    throw new Error(`Unsupported sharing envelope algorithm: ${envelope?.alg ?? 'unknown'}`);
  }
  const salt = base64ToBytes(envelope.salt);
  const iv = base64ToBytes(envelope.iv);
  const ct = base64ToBytes(envelope.ciphertext);
  const sharedKey = await deriveAesKeyFromECDH(recipientPrivateKey, senderPublicKey, salt, 'decrypt');
  const pt = await subtle().decrypt({ name: 'AES-GCM', iv }, sharedKey, ct);
  return JSON.parse(new TextDecoder().decode(pt));
}
