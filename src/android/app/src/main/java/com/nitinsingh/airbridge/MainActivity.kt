package com.nitinsingh.airbridge

import android.app.PendingIntent
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Environment
import android.service.quicksettings.TileService
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import org.json.JSONObject
import java.io.DataInputStream
import java.io.File
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket

class MainActivity : AppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val prefs = getSharedPreferences("airbridge", MODE_PRIVATE)

        val layout = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(48, 64, 48, 48)
        }
        val title = TextView(this).apply {
            text = "AirBridge — Zero-Bloat LAN Sync"
            textSize = 20f
        }
        val secretInput = EditText(this).apply {
            hint = "Pairing Secret"
            setText(prefs.getString("secret", "airbridge-local-dev-secret"))
        }
        val hostInput = EditText(this).apply {
            hint = "Windows PC IP (auto via beacon or manual)"
            setText(prefs.getString("host", "192.168.1.10"))
        }
        val statusText = TextView(this).apply { text = "LAN Listener Active (:47777)" }
        val sendClipBtn = Button(this).apply { text = "Push Clipboard to Windows" }

        // Start bidirectional LAN receiver (Text, Screenshot Image, File)
        val secret = secretInput.text.toString()
        CoroutineScope(Dispatchers.IO).launch {
            LanTransportClient.startInboundListener(this@MainActivity, 47777, secret) { msg ->
                runOnUiThread { statusText.text = msg }
            }
        }

        sendClipBtn.setOnClickListener {
            val sec = secretInput.text.toString()
            val host = hostInput.text.toString()
            prefs.edit().putString("secret", sec).putString("host", host).apply()

            val cm = getSystemService(CLIPBOARD_SERVICE) as ClipboardManager
            val clipText = cm.primaryClip?.getItemAt(0)?.coerceToText(this)?.toString().orEmpty()
            if (clipText.isEmpty()) {
                statusText.text = "Clipboard empty"
                return@setOnClickListener
            }
            CoroutineScope(Dispatchers.IO).launch {
                val ok = LanTransportClient.sendClipboard(host, 47777, sec, clipText)
                runOnUiThread { statusText.text = if (ok) "Sent encrypted clipboard!" else "LAN send failed" }
            }
        }

        layout.addView(title)
        layout.addView(secretInput)
        layout.addView(hostInput)
        layout.addView(sendClipBtn)
        layout.addView(statusText)
        setContentView(layout)
    }
}

class QuickSyncTileService : TileService() {
    override fun onClick() {
        super.onClick()
        val intent = Intent(this, ClipboardTrampolineActivity::class.java).apply {
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        }
        if (Build.VERSION.SDK_INT >= 34) {
            val pi = PendingIntent.getActivity(
                this,
                0,
                intent,
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            startActivityAndCollapse(pi)
        } else {
            @Suppress("DEPRECATION")
            startActivityAndCollapse(intent)
        }
    }
}

class ClipboardTrampolineActivity : AppCompatActivity() {
    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (!hasFocus) return
        val prefs = getSharedPreferences("airbridge", MODE_PRIVATE)
        val secret = prefs.getString("secret", "airbridge-local-dev-secret").orEmpty()
        val host = prefs.getString("host", "192.168.1.10").orEmpty()
        val cm = getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
        val txt = cm.primaryClip?.getItemAt(0)?.coerceToText(this)?.toString().orEmpty()
        if (txt.isNotEmpty()) {
            CoroutineScope(Dispatchers.IO).launch {
                LanTransportClient.sendClipboard(host, 47777, secret, txt)
            }
        }
        finish()
    }
}

class ShareReceiverActivity : AppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val prefs = getSharedPreferences("airbridge", MODE_PRIVATE)
        val secret = prefs.getString("secret", "airbridge-local-dev-secret").orEmpty()
        val host = prefs.getString("host", "192.168.1.10").orEmpty()

        when (intent?.action) {
            Intent.ACTION_SEND -> {
                val sharedText = intent.getStringExtra(Intent.EXTRA_TEXT)
                @Suppress("DEPRECATION")
                val uri = intent.getParcelableExtra<Uri>(Intent.EXTRA_STREAM)
                val mime = intent.type.orEmpty()
                CoroutineScope(Dispatchers.IO).launch {
                    if (!sharedText.isNullOrEmpty()) {
                        LanTransportClient.sendClipboard(host, 47777, secret, sharedText)
                    } else if (uri != null) {
                        contentResolver.openInputStream(uri)?.use { stream ->
                            val bytes = stream.readBytes()
                            if (mime.startsWith("image/")) {
                                LanTransportClient.sendImage(host, 47777, secret, bytes)
                            } else {
                                LanTransportClient.sendFile(host, 47777, secret, "android_share_${System.currentTimeMillis()}.bin", bytes)
                            }
                        }
                    }
                    runOnUiThread { finish() }
                }
            }
            else -> finish()
        }
    }
}

object LanTransportClient {
    fun sendClipboard(host: String, port: Int, secret: String, text: String): Boolean = runCatching {
        val key = CryptoEngine.deriveRoomKey(secret)
        val frame = CryptoEngine.sealFrame(key, CryptoEngine.TYPE_CLIP_TEXT, text.toByteArray(Charsets.UTF_8))
        Socket(host, port).use { it.getOutputStream().write(frame) }
        true
    }.getOrDefault(false)

    fun sendImage(host: String, port: Int, secret: String, pngBytes: ByteArray): Boolean = runCatching {
        val key = CryptoEngine.deriveRoomKey(secret)
        val frame = CryptoEngine.sealFrame(key, CryptoEngine.TYPE_CLIP_IMAGE, pngBytes)
        Socket(host, port).use { it.getOutputStream().write(frame) }
        true
    }.getOrDefault(false)

    fun sendFile(host: String, port: Int, secret: String, name: String, data: ByteArray): Boolean = runCatching {
        val key = CryptoEngine.deriveRoomKey(secret)
        val metaJson = JSONObject().put("name", name).put("size", data.size).put("sha256", "").toString()
        val metaFrame = CryptoEngine.sealFrame(key, CryptoEngine.TYPE_FILE_META, metaJson.toByteArray())
        val dataFrame = CryptoEngine.sealFrame(key, CryptoEngine.TYPE_FILE_DATA, data)
        Socket(host, port).use { sock ->
            sock.getOutputStream().apply {
                write(metaFrame)
                write(dataFrame)
            }
        }
        true
    }.getOrDefault(false)

    fun startInboundListener(context: Context, port: Int, secret: String, onStatus: (String) -> Unit) {
        runCatching {
            val key = CryptoEngine.deriveRoomKey(secret)
            val server = ServerSocket(port)
            val dlDir = File(context.getExternalFilesDir(Environment.DIRECTORY_DOWNLOADS), "AirBridge").apply { mkdirs() }
            while (true) {
                val sock = server.accept()
                CoroutineScope(Dispatchers.IO).launch {
                    sock.use { s ->
                        val dis = DataInputStream(s.getInputStream())
                        var pendingName = "received_${System.currentTimeMillis()}.bin"
                        while (true) {
                            val magic = ByteArray(4)
                            if (runCatching { dis.readFully(magic) }.isFailure) break
                            if (String(magic, Charsets.US_ASCII) != "AB01") break
                            val ftype = dis.readByte()
                            val iv = ByteArray(12).also { dis.readFully(it) }
                            val len = dis.readInt()
                            if (len <= 0 || len > 16 * 1024 * 1024) break
                            val cipher = ByteArray(len).also { dis.readFully(it) }
                            val plain = CryptoEngine.openFrame(key, ftype, iv, cipher)
                            when (ftype) {
                                CryptoEngine.TYPE_CLIP_TEXT -> {
                                    val txt = String(plain, Charsets.UTF_8)
                                    val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                                    cm.setPrimaryClip(ClipData.newPlainText("AirBridge", txt))
                                    onStatus("Received clipboard text")
                                }
                                CryptoEngine.TYPE_CLIP_IMAGE -> {
                                    val out = File(dlDir, "screenshot_${System.currentTimeMillis()}.png")
                                    out.writeBytes(plain)
                                    onStatus("Saved screenshot: ${out.name}")
                                }
                                CryptoEngine.TYPE_FILE_META -> {
                                    val safe = File(JSONObject(String(plain)).optString("name", "file.bin")).name
                                    if (safe.isNotBlank() && safe != "." && safe != "..") pendingName = safe
                                }
                                CryptoEngine.TYPE_FILE_DATA -> {
                                    val out = File(dlDir, pendingName)
                                    out.writeBytes(plain)
                                    onStatus("Saved file: ${out.name}")
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    fun broadcastDiscoveryBeacon(deviceName: String, secret: String) {
        val payload = JSONObject()
            .put("device_name", deviceName)
            .put("platform", "android")
            .put("port", 47777)
            .put("room_hash", CryptoEngine.roomHashHex(secret))
            .toString()
            .toByteArray()
        DatagramSocket().use { sock ->
            val group = InetAddress.getByName("239.255.77.77")
            sock.send(DatagramPacket(payload, payload.size, group, 47776))
        }
    }
}
