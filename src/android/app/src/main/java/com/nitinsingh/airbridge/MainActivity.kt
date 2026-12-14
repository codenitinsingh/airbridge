package com.nitinsingh.airbridge

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Bundle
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
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress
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
        val statusText = TextView(this).apply { text = "Ready" }
        val sendClipBtn = Button(this).apply { text = "Push Clipboard to Windows" }

        sendClipBtn.setOnClickListener {
            val secret = secretInput.text.toString()
            val host = hostInput.text.toString()
            prefs.edit().putString("secret", secret).putString("host", host).apply()

            val cm = getSystemService(CLIPBOARD_SERVICE) as ClipboardManager
            val clipText = cm.primaryClip?.getItemAt(0)?.coerceToText(this)?.toString().orEmpty()
            if (clipText.isEmpty()) {
                statusText.text = "Clipboard empty"
                return@setOnClickListener
            }
            CoroutineScope(Dispatchers.IO).launch {
                val ok = LanTransportClient.sendClipboard(host, 47777, secret, clipText)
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
        startActivityAndCollapse(intent)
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
                val uri = intent.getParcelableExtra<Uri>(Intent.EXTRA_STREAM)
                CoroutineScope(Dispatchers.IO).launch {
                    if (!sharedText.isNullOrEmpty()) {
                        LanTransportClient.sendClipboard(host, 47777, secret, sharedText)
                    } else if (uri != null) {
                        contentResolver.openInputStream(uri)?.use { stream ->
                            val bytes = stream.readBytes()
                            LanTransportClient.sendFile(host, 47777, secret, "android_share_${System.currentTimeMillis()}.bin", bytes)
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
