import { ctr } from "@noble/ciphers/aes";
import { secp256k1 } from "@noble/curves/secp256k1";
import { hmac } from "@noble/hashes/hmac";
import { sha256 } from "@noble/hashes/sha2";

// go-ethereum ECIES for secp256k1: AES-128-CTR and HMAC-SHA256.
// Ciphertext is the 65-byte ephemeral key, the 16-byte IV, the ciphertext, and a 32-byte MAC.
const keyLen = 16;

type Bytes = Uint8Array<ArrayBufferLike>;

export type TeePoint = { x: Bytes; y: Bytes };

// encryptFlake encrypts a fixed-width plaintext to a TEE public key.
// Pass ephemeralKey and iv only for the committed test vector.
export function encryptFlake(
  tee: TeePoint | Bytes,
  plaintext: Bytes,
  ephemeralKey: Bytes = secp256k1.utils.randomPrivateKey(),
  iv: Bytes = crypto.getRandomValues(new Uint8Array(16)),
): Uint8Array {
  if (iv.length !== 16) throw new Error("IV must be 16 bytes");
  const pub = uncompressed(tee);
  const ephPub = secp256k1.getPublicKey(ephemeralKey, false);
  const sharedPoint = secp256k1.getSharedSecret(ephemeralKey, pub, false);
  const z = sharedPoint.subarray(1, 33);
  const derived = concatKDF(z, keyLen * 2);
  const ke = derived.subarray(0, keyLen);
  const km = sha256(derived.subarray(keyLen));
  const stream = ctr(ke, iv).encrypt(plaintext);
  const em = concat(iv, stream);
  const mac = hmac(sha256, km, em);
  return concat(ephPub, em, mac);
}

function uncompressed(tee: TeePoint | Bytes): Uint8Array {
  if (tee instanceof Uint8Array) {
    if (tee.length === 65 && tee[0] === 4) return tee;
    if (tee.length === 64) return concat(new Uint8Array([4]), tee);
    throw new Error("TEE public key must be 64 or 65 bytes");
  }
  if (tee.x.length !== 32 || tee.y.length !== 32) throw new Error("TEE point coordinates must be 32 bytes");
  return concat(new Uint8Array([4]), tee.x, tee.y);
}

// NIST SP 800-56 concatenation KDF, the same counter||z||s1 construction, with s1 empty.
function concatKDF(z: Bytes, length: number): Uint8Array {
  const out = new Uint8Array(length);
  const counter = new Uint8Array(4);
  const view = new DataView(counter.buffer);
  let filled = 0;
  for (let i = 1; filled < length; i++) {
    view.setUint32(0, i);
    const block = sha256(concat(counter, z));
    const take = Math.min(block.length, length - filled);
    out.set(block.subarray(0, take), filled);
    filled += take;
  }
  return out;
}

function concat(...parts: Bytes[]): Uint8Array {
  const out = new Uint8Array(parts.reduce((n, p) => n + p.length, 0));
  let offset = 0;
  for (const part of parts) {
    out.set(part, offset);
    offset += part.length;
  }
  return out;
}
