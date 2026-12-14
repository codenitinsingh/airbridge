package com.nitinsingh.airbridge

import java.nio.ByteBuffer
import java.security.MessageDigest
import java.security.SecureRandom
import javax.crypto.Cipher
import javax.crypto.Mac
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec

object CryptoEngine {
    private val MAGIC = "AB01".toByteArray(Charsets.US_ASCII)
    private const val NONCE_SIZE = 12
    const val TYPE_CLIP_TEXT: Byte = 0x01
    const val TYPE_CLIP_IMAGE: Byte = 0x02
    const val TYPE_FILE_META: Byte = 0x03
    const val TYPE_FILE_DATA: Byte = 0x04

    fun deriveRoomKey(secret: String): ByteArray {
        val extract = Mac.getInstance("HmacSHA256").apply {
            init(SecretKeySpec("airbridge-salt-v1".toByteArray(), "HmacSHA256"))
        }.doFinal(secret.toByteArray())

        return Mac.getInstance("HmacSHA256").apply {
            init(SecretKeySpec(extract, "HmacSHA256"))
            update("airbridge-aes256gcm-key-v1".toByteArray())
            update(0x01.toByte())
        }.doFinal()
    }

    fun roomHashHex(secret: String): String {
        val digest = MessageDigest.getInstance("SHA-256")
            .digest("airbridge-room-v1:$secret".toByteArray())
        return digest.joinToString("") { "%02x".format(it) }
    }

    fun sealFrame(key: ByteArray, frameType: Byte, plaintext: ByteArray): ByteArray {
        val iv = ByteArray(NONCE_SIZE).also { SecureRandom().nextBytes(it) }
        val cipher = Cipher.getInstance("AES/GCM/NoPadding").apply {
            init(Cipher.ENCRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(128, iv))
            updateAAD(byteArrayOf(frameType))
        }
        val ciphertext = cipher.doFinal(plaintext)
        return ByteBuffer.allocate(4 + 1 + NONCE_SIZE + 4 + ciphertext.size)
            .put(MAGIC)
            .put(frameType)
            .put(iv)
            .putInt(ciphertext.size)
            .put(ciphertext)
            .array()
    }

    fun openFrame(key: ByteArray, frameType: Byte, iv: ByteArray, ciphertext: ByteArray): ByteArray {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding").apply {
            init(Cipher.DECRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(128, iv))
            updateAAD(byteArrayOf(frameType))
        }
        return cipher.doFinal(ciphertext)
    }
}
