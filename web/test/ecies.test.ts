import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { hexToBytes } from "viem";
import { secp256k1 } from "@noble/curves/secp256k1";
import { encryptFlake } from "../lib/ecies";
import { canonical } from "../lib/flake";

function bytes(hex: `0x${string}`): Uint8Array {
  return Uint8Array.from(hexToBytes(hex));
}

// fakenode's published test key. It is not a production TEE key.
const teePrivate = bytes("0x4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318");
const ephemeral = bytes("0x0101010101010101010101010101010101010101010101010101010101010101");
const iv = bytes("0x02020202020202020202020202020202");
const ciphertext =
  "041b84c5567b126440995d3ed5aaba0565d71e1834604819ff9c17f5e9d5dd078f70beaf8f588b541507fed6a642c5ab42dfdf8120a7f639de5122d47a69a8e8d102020202020202020202020202020202eca6413f4290a5ea7465e176a6f3fb310743ab423b522061efbd7bcf686cc5b9fd564e6641c549aa8f29ef9a86d4a9fa69ec6ba030d771b0f472a9ca24622b004624640d9831a766b059b6e0d3e64797842f60add26a87b8920032e2b3a03995ff9cc7d5d0ab7f28ec958ff337e0d652bd672ab6c74ea5660ab99844a4946366b0ea92507f3a34177e268a28d2a865fe424239de65ab57b26f8b2c125d7c0cda1d68f9f3e37432841d8c354ab0f42c0e306d60398e9b1b9734635bc8c1";

describe("browser ECIES", () => {
  it("matches the ciphertext go-ethereum decrypts", () => {
    const pub = secp256k1.getPublicKey(teePrivate, false);
    const plain = canonical(1n, "0x00000000000000000000000000000000000a11ce", "Y", "0123456789abcdef0123456789abcdef");
    assert.equal(plain.length, 157);
    const out = encryptFlake(pub, new TextEncoder().encode(plain), ephemeral, iv);
    assert.equal(Buffer.from(out).toString("hex"), ciphertext);
  });
});
