import java.security.KeyPair
import java.security.KeyPairGenerator
import java.security.Signature
import javax.crypto.Cipher
import javax.crypto.KeyAgreement
import org.bouncycastle.crypto.generators.RSAKeyPairGenerator
import org.bouncycastle.crypto.signers.Ed25519Signer

class QuantumVulnerableCrypto {

    fun rsaKeyPair(): KeyPair {
        // ruleid: codacy.kotlin.security.quantum-vulnerable-crypto
        val generator = KeyPairGenerator.getInstance("RSA")
        generator.initialize(3072)
        return generator.generateKeyPair()
    }

    fun signEcdsa(keyPair: KeyPair, data: ByteArray): ByteArray {
        // ruleid: codacy.kotlin.security.quantum-vulnerable-crypto
        val signature = Signature.getInstance("SHA256withECDSA")
        signature.initSign(keyPair.private)
        signature.update(data)
        return signature.sign()
    }

    fun decryptRsa(keyPair: KeyPair, data: ByteArray): ByteArray {
        // ruleid: codacy.kotlin.security.quantum-vulnerable-crypto
        val cipher = Cipher.getInstance("RSA/ECB/PKCS1Padding")
        cipher.init(Cipher.DECRYPT_MODE, keyPair.private)
        return cipher.doFinal(data)
    }

    fun diffieHellman(): KeyAgreement {
        // ruleid: codacy.kotlin.security.quantum-vulnerable-crypto
        return KeyAgreement.getInstance("DiffieHellman")
    }

    fun bouncyCastle() {
        // ruleid: codacy.kotlin.security.quantum-vulnerable-crypto
        val generator = RSAKeyPairGenerator()
        // ruleid: codacy.kotlin.security.quantum-vulnerable-crypto
        val signer = Ed25519Signer()
    }

    fun postQuantumAndSymmetricAlgorithms() {
        // ok: codacy.kotlin.security.quantum-vulnerable-crypto
        val mlDsa = KeyPairGenerator.getInstance("ML-DSA")
        // ok: codacy.kotlin.security.quantum-vulnerable-crypto
        val signature = Signature.getInstance("ML-DSA-87")
        // ok: codacy.kotlin.security.quantum-vulnerable-crypto
        val aes = Cipher.getInstance("AES/GCM/NoPadding")
    }
}
