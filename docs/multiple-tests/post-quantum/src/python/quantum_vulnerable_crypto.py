import hashlib
import os

import ecdsa
import nacl.signing
import rsa
from Crypto.Cipher import AES, PKCS1_OAEP
from Crypto.PublicKey import ECC, RSA
from Crypto.Signature import pss
from cryptography.hazmat.primitives import hashes
from cryptography.hazmat.primitives.asymmetric import dh, ec, padding
from cryptography.hazmat.primitives.asymmetric import rsa as crypto_rsa
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.asymmetric.x25519 import X25519PrivateKey, X25519PublicKey
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
from nacl.public import Box, PrivateKey


def pyca_cryptography(data, peer_public_bytes):
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    rsa_key = crypto_rsa.generate_private_key(public_exponent=65537, key_size=4096)
    ciphertext = rsa_key.public_key().encrypt(
        data,
        # ruleid: codacy.python.security.quantum-vulnerable-crypto
        padding.OAEP(mgf=padding.MGF1(algorithm=hashes.SHA256()), algorithm=hashes.SHA256(), label=None),
    )

    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    ec_key = ec.generate_private_key(ec.SECP384R1())
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    signature = ec_key.sign(data, ec.ECDSA(hashes.SHA256()))

    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    ed_key = Ed25519PrivateKey.generate()

    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    x_key = X25519PrivateKey.generate()
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    peer = X25519PublicKey.from_public_bytes(peer_public_bytes)
    shared = x_key.exchange(peer)

    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    parameters = dh.generate_parameters(generator=2, key_size=2048)
    return ciphertext, signature, ed_key.sign(data), shared, parameters


def pycryptodome(data):
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    key = RSA.generate(3072)
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    cipher = PKCS1_OAEP.new(key.publickey())
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    signer = pss.new(key)
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    ecc_key = ECC.generate(curve="P-256")
    return cipher.encrypt(data), signer, ecc_key


def other_libraries(message):
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    public_key, private_key = rsa.newkeys(2048)
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    signing_key = ecdsa.SigningKey.generate(curve=ecdsa.NIST256p)
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    nacl_signing_key = nacl.signing.SigningKey.generate()
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    sender = PrivateKey.generate()
    # ruleid: codacy.python.security.quantum-vulnerable-crypto
    box = Box(sender, sender.public_key)
    return rsa.encrypt(message, public_key), signing_key, nacl_signing_key, box


def symmetric_and_hashing(data):
    # ok: codacy.python.security.quantum-vulnerable-crypto
    key = AESGCM.generate_key(bit_length=256)
    # ok: codacy.python.security.quantum-vulnerable-crypto
    nonce = os.urandom(12)
    # ok: codacy.python.security.quantum-vulnerable-crypto
    ciphertext = AESGCM(key).encrypt(nonce, data, None)
    # ok: codacy.python.security.quantum-vulnerable-crypto
    aes = AES.new(key, AES.MODE_GCM)
    # ok: codacy.python.security.quantum-vulnerable-crypto
    digest = hashlib.sha3_256(data).hexdigest()
    return ciphertext, aes, digest
