import java.security.KeyFactory;
import java.security.KeyPair;
import java.security.KeyPairGenerator;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.security.Signature;
import java.security.spec.ECGenParameterSpec;
import javax.crypto.Cipher;
import javax.crypto.KEM;
import javax.crypto.KeyAgreement;
import javax.crypto.KeyGenerator;
import javax.crypto.Mac;
import org.bouncycastle.crypto.engines.RSAEngine;
import org.bouncycastle.crypto.encodings.OAEPEncoding;
import org.bouncycastle.crypto.generators.Ed25519KeyPairGenerator;
import org.bouncycastle.crypto.signers.ECDSASigner;
import org.bouncycastle.crypto.agreement.X25519Agreement;

public class QuantumVulnerableCrypto {

    private static final String KEY_ALGORITHM = "RSA";

    public KeyPair rsaKeyPair() throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        KeyPairGenerator generator = KeyPairGenerator.getInstance("RSA");
        generator.initialize(4096);
        return generator.generateKeyPair();
    }

    public KeyPair rsaKeyPairFromConstant() throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        KeyPairGenerator generator = KeyPairGenerator.getInstance(KEY_ALGORITHM);
        return generator.generateKeyPair();
    }

    public KeyPair ecKeyPair() throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        KeyPairGenerator generator = KeyPairGenerator.getInstance("EC", "BC");
        generator.initialize(new ECGenParameterSpec("secp256r1"));
        return generator.generateKeyPair();
    }

    public byte[] signRsa(KeyPair keyPair, byte[] data) throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        Signature signature = Signature.getInstance("SHA256withRSA");
        signature.initSign(keyPair.getPrivate());
        signature.update(data);
        return signature.sign();
    }

    public byte[] signEcdsa(KeyPair keyPair, byte[] data) throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        Signature signature = java.security.Signature.getInstance("SHA384withECDSA");
        signature.initSign(keyPair.getPrivate());
        signature.update(data);
        return signature.sign();
    }

    public byte[] signEd25519(KeyPair keyPair, byte[] data) throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        Signature signature = Signature.getInstance("Ed25519");
        signature.initSign(keyPair.getPrivate());
        signature.update(data);
        return signature.sign();
    }

    public byte[] encryptRsaOaep(KeyPair keyPair, byte[] data) throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        Cipher cipher = Cipher.getInstance("RSA/ECB/OAEPWithSHA-256AndMGF1Padding");
        cipher.init(Cipher.ENCRYPT_MODE, keyPair.getPublic());
        return cipher.doFinal(data);
    }

    public byte[] ecdhSharedSecret(KeyPair mine, KeyPair theirs) throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        KeyAgreement agreement = KeyAgreement.getInstance("ECDH");
        agreement.init(mine.getPrivate());
        agreement.doPhase(theirs.getPublic(), true);
        return agreement.generateSecret();
    }

    public KeyAgreement x25519() throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        return KeyAgreement.getInstance("X25519");
    }

    public KeyFactory dsaKeyFactory() throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        return KeyFactory.getInstance("DSA");
    }

    public KEM dhkem() throws Exception {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        return KEM.getInstance("DHKEM");
    }

    public void bouncyCastleLightweightApi() {
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        OAEPEncoding oaep = new OAEPEncoding(new RSAEngine());
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        Ed25519KeyPairGenerator ed25519 = new Ed25519KeyPairGenerator();
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        ECDSASigner signer = new ECDSASigner();
        // ruleid: codacy.java.security.quantum-vulnerable-crypto
        X25519Agreement agreement = new X25519Agreement();
    }

    public void postQuantumAndSymmetricAlgorithms() throws Exception {
        // ok: codacy.java.security.quantum-vulnerable-crypto
        KeyPairGenerator mlKem = KeyPairGenerator.getInstance("ML-KEM");
        // ok: codacy.java.security.quantum-vulnerable-crypto
        KeyPairGenerator mlDsa = KeyPairGenerator.getInstance("ML-DSA-65");
        // ok: codacy.java.security.quantum-vulnerable-crypto
        Signature mlDsaSignature = Signature.getInstance("ML-DSA");
        // ok: codacy.java.security.quantum-vulnerable-crypto
        KEM kem = KEM.getInstance("ML-KEM");
        // ok: codacy.java.security.quantum-vulnerable-crypto
        Cipher aes = Cipher.getInstance("AES/GCM/NoPadding");
        // ok: codacy.java.security.quantum-vulnerable-crypto
        KeyGenerator aesKey = KeyGenerator.getInstance("AES");
        // ok: codacy.java.security.quantum-vulnerable-crypto
        Mac hmac = Mac.getInstance("HmacSHA256");
        // ok: codacy.java.security.quantum-vulnerable-crypto
        MessageDigest sha = MessageDigest.getInstance("SHA-256");
        // ok: codacy.java.security.quantum-vulnerable-crypto
        SecureRandom random = SecureRandom.getInstance("DRBG");
    }
}
