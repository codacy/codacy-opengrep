import CryptoKit
import Foundation
import Security

struct QuantumVulnerableCrypto {
    func signWithP256(_ data: Data) throws -> P256.Signing.ECDSASignature {
        // ruleid: codacy.swift.security.quantum-vulnerable-crypto
        let privateKey = P256.Signing.PrivateKey()
        return try privateKey.signature(for: data)
    }

    func agreeWithCurve25519(_ peerRaw: Data) throws -> SharedSecret {
        // ruleid: codacy.swift.security.quantum-vulnerable-crypto
        let privateKey = Curve25519.KeyAgreement.PrivateKey()
        // ruleid: codacy.swift.security.quantum-vulnerable-crypto
        let peer = try Curve25519.KeyAgreement.PublicKey(rawRepresentation: peerRaw)
        return try privateKey.sharedSecretFromKeyAgreement(with: peer)
    }

    func secureEnclaveKey() throws -> SecureEnclave.P256.Signing.PrivateKey {
        // ruleid: codacy.swift.security.quantum-vulnerable-crypto
        return try SecureEnclave.P256.Signing.PrivateKey()
    }

    func keychainRsaKey() -> SecKey? {
        let attributes: [String: Any] = [
            // ruleid: codacy.swift.security.quantum-vulnerable-crypto
            kSecAttrKeyType as String: kSecAttrKeyTypeRSA,
            kSecAttrKeySizeInBits as String: 4096,
        ]
        var error: Unmanaged<CFError>?
        return SecKeyCreateRandomKey(attributes as CFDictionary, &error)
    }

    func encryptWithSecKey(_ publicKey: SecKey, _ data: Data) -> Data? {
        var error: Unmanaged<CFError>?
        // ruleid: codacy.swift.security.quantum-vulnerable-crypto
        return SecKeyCreateEncryptedData(publicKey, .rsaEncryptionOAEPSHA256, data as CFData, &error) as Data?
    }

    func symmetricAndHashing(_ data: Data) throws -> Data {
        // ok: codacy.swift.security.quantum-vulnerable-crypto
        let key = SymmetricKey(size: .bits256)
        // ok: codacy.swift.security.quantum-vulnerable-crypto
        let sealed = try AES.GCM.seal(data, using: key)
        // ok: codacy.swift.security.quantum-vulnerable-crypto
        let digest = SHA256.hash(data: data)
        return sealed.combined! + Data(digest)
    }
}
