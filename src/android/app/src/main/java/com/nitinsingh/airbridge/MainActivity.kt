package com.nitinsingh.airbridge

import android.app.PendingIntent
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.net.wifi.WifiManager
import android.os.Build
import android.os.Bundle
import android.os.Environment
import android.service.quicksettings.TileService
import android.view.Gravity
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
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
import java.net.Inet4Address
import java.net.InetAddress
import java.net.NetworkInterface
import java.net.ServerSocket
import java.net.Socket

class MainActivity : AppCompatActivity() {

    private fun glassPanel(fillHex: String, strokeHex: String, radiusDp: Float = 20f): GradientDrawable {
        val density = resources.displayMetrics.density
        return GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radiusDp * density
            setColor(Color.parseColor(fillHex))
            setStroke((1 * density).toInt().coerceAtLeast(1), Color.parseColor(strokeHex))
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val prefs = getSharedPreferences("airbridge", MODE_PRIVATE)
        val d = resources.displayMetrics.density
        fun dp(v: Int) = (v * d).toInt()

        val rootScroll = ScrollView(this).apply {
            setBackgroundColor(Color.parseColor("#080C14"))
            isFillViewport = true
        }

        val container = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(20), dp(40), dp(20), dp(28))
        }

        val badge = TextView(this).apply {
            text = "LOCAL-FIRST LAN + BLE • AUTO-DISCOVERY"
            textSize = 11f
            typeface = Typeface.MONOSPACE
            setTextColor(Color.parseColor("#38BDF8"))
            setPadding(dp(12), dp(6), dp(12), dp(6))
            background = glassPanel("#1A38BDF8", "#4438BDF8", 99f)
            layoutParams = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.WRAP_CONTENT,
                LinearLayout.LayoutParams.WRAP_CONTENT
            ).apply { bottomMargin = dp(12) }
        }

        val title = TextView(this).apply {
            text = "AirBridge"
            textSize = 28f
            typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
            setTextColor(Color.parseColor("#F8FAFC"))
        }

        val subtitle = TextView(this).apply {
            text = "Instant AES-256-GCM clipboard, screenshot & file bridge."
            textSize = 14f
            setTextColor(Color.parseColor("#94A3B8"))
            setPadding(0, dp(4), 0, dp(20))
        }

        val pairingCard = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(18), dp(18), dp(18), dp(18))
            background = glassPanel("#CC111827", "#26FFFFFF", 20f)
            layoutParams = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT
            ).apply { bottomMargin = dp(16) }
        }

        val cardTitle = TextView(this).apply {
            text = "Auto-Discovered Wi-Fi Pairing"
            textSize = 16f
            typeface = Typeface.DEFAULT_BOLD
            setTextColor(Color.parseColor("#F8FAFC"))
            setPadding(0, 0, 0, dp(10))
        }

        val secretInput = EditText(this).apply {
            hint = "Shared Pairing Secret"
            setHintTextColor(Color.parseColor("#64748B"))
            setTextColor(Color.parseColor("#F8FAFC"))
            setPadding(dp(14), dp(12), dp(14), dp(12))
            background = glassPanel("#99090D16", "#22FFFFFF", 12f)
            setText(prefs.getString("secret", "airbridge-local-dev-secret"))
            layoutParams = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT
            ).apply { bottomMargin = dp(10) }
        }

        val hostInput = EditText(this).apply {
            hint = "Searching Windows PC on Wi-Fi..."
            setHintTextColor(Color.parseColor("#64748B"))
            setTextColor(Color.parseColor("#F8FAFC"))
            setPadding(dp(14), dp(12), dp(14), dp(12))
            background = glassPanel("#99090D16", "#22FFFFFF", 12f)
            // No hardcoded dummy IP; load previously discovered IP if any
            setText(prefs.getString("host", ""))
            layoutParams = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT
            ).apply { bottomMargin = dp(12) }
        }

        val btnRow = LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            layoutParams = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT
            )
        }

        val scanBtn = Button(this).apply {
            text = "Scan Wi-Fi"
            isAllCaps = false
            textSize = 14f
            setTextColor(Color.parseColor("#F8FAFC"))
            background = glassPanel("#CC1E293B", "#44FFFFFF", 14f)
            setPadding(dp(14), dp(14), dp(14), dp(14))
            layoutParams = LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f).apply {
                rightMargin = dp(8)
            }
        }

        val sendClipBtn = Button(this).apply {
            text = "Push Clipboard"
            isAllCaps = false
            textSize = 14f
            setTextColor(Color.parseColor("#080C14"))
            typeface = Typeface.DEFAULT_BOLD
            background = glassPanel("#FF38BDF8", "#66FFFFFF", 14f)
            setPadding(dp(14), dp(14), dp(14), dp(14))
            layoutParams = LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1.5f)
        }

        val statusCard = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(18), dp(16), dp(18), dp(16))
            background = glassPanel("#B3111827", "#2038BDF8", 18f)
        }

        val statusLabel = TextView(this).apply {
            text = "LIVE BRIDGE STATUS"
            textSize = 11f
            typeface = Typeface.MONOSPACE
            setTextColor(Color.parseColor("#94A3B8"))
        }

        val statusText = TextView(this).apply {
            text = "Scanning Wi-Fi for AirBridge Windows daemon..."
            textSize = 14f
            setTextColor(Color.parseColor("#38BDF8"))
            setPadding(0, dp(6), 0, 0)
            gravity = Gravity.START
        }

        fun runAutoDiscovery(sec: String) {
            CoroutineScope(Dispatchers.IO).launch {
                val found = LanTransportClient.discoverWindowsHost(this@MainActivity, sec)
                runOnUiThread {
                    if (found != null) {
                        hostInput.setText(found.first)
                        prefs.edit().putString("host", found.first).putString("secret", sec).apply()
                        statusText.setTextColor(Color.parseColor("#10B981"))
                        statusText.text = "Connected to ${found.second} (${found.first}:47777)"
                    } else if (hostInput.text.isNullOrBlank()) {
                        statusText.setTextColor(Color.parseColor("#FBBF24"))
                        statusText.text = "PC not found yet — ensure same Wi-Fi & AirBridge.exe running"
                    }
                }
            }
        }

        // Start bidirectional LAN receiver + automatic Wi-Fi discovery on launch
        val initialSecret = secretInput.text.toString()
        CoroutineScope(Dispatchers.IO).launch {
            LanTransportClient.startInboundListener(this@MainActivity, 47777, initialSecret) { msg ->
                runOnUiThread {
                    statusText.setTextColor(Color.parseColor("#10B981"))
                    statusText.text = msg
                }
            }
        }
        runAutoDiscovery(initialSecret)

        scanBtn.setOnClickListener {
            statusText.setTextColor(Color.parseColor("#38BDF8"))
            statusText.text = "Scanning local Wi-Fi..."
            runAutoDiscovery(secretInput.text.toString())
        }

        sendClipBtn.setOnClickListener {
            val sec = secretInput.text.toString()
            var host = hostInput.text.toString().trim()
            val cm = getSystemService(CLIPBOARD_SERVICE) as ClipboardManager
            val clipText = cm.primaryClip?.getItemAt(0)?.coerceToText(this)?.toString().orEmpty()
            if (clipText.isEmpty()) {
                statusText.setTextColor(Color.parseColor("#FBBF24"))
                statusText.text = "Clipboard empty — copy text or use Quick Tile"
                return@setOnClickListener
            }

            CoroutineScope(Dispatchers.IO).launch {
                if (host.isEmpty()) {
                    host = LanTransportClient.discoverWindowsHost(this@MainActivity, sec)?.first.orEmpty()
                    if (host.isNotEmpty()) {
                        runOnUiThread { hostInput.setText(host) }
                    }
                }
                if (host.isEmpty()) {
                    runOnUiThread {
                        statusText.setTextColor(Color.parseColor("#EF4444"))
                        statusText.text = "No Windows PC found on Wi-Fi — tap Scan Wi-Fi"
                    }
                    return@launch
                }
                prefs.edit().putString("secret", sec).putString("host", host).apply()
                val ok = LanTransportClient.sendClipboard(host, 47777, sec, clipText)
                runOnUiThread {
                    if (ok) {
                        statusText.setTextColor(Color.parseColor("#10B981"))
                        statusText.text = "Encrypted & beamed to $host:47777"
                    } else {
                        statusText.setTextColor(Color.parseColor("#EF4444"))
                        statusText.text = "Could not reach $host:47777 — check Windows Firewall / Wi-Fi"
                    }
                }
            }
        }

        btnRow.addView(scanBtn)
        btnRow.addView(sendClipBtn)

        pairingCard.addView(cardTitle)
        pairingCard.addView(secretInput)
        pairingCard.addView(hostInput)
        pairingCard.addView(btnRow)

        statusCard.addView(statusLabel)
        statusCard.addView(statusText)

        container.addView(badge)
        container.addView(title)
        container.addView(subtitle)
        container.addView(pairingCard)
        container.addView(statusCard)
        rootScroll.addView(container)
        setContentView(rootScroll)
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
        var host = prefs.getString("host", "").orEmpty()
        val cm = getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
        val txt = cm.primaryClip?.getItemAt(0)?.coerceToText(this)?.toString().orEmpty()
        if (txt.isNotEmpty()) {
            CoroutineScope(Dispatchers.IO).launch {
                if (host.isEmpty()) {
                    host = LanTransportClient.discoverWindowsHost(this@ClipboardTrampolineActivity, secret)?.first.orEmpty()
                    if (host.isNotEmpty()) prefs.edit().putString("host", host).apply()
                }
                if (host.isNotEmpty()) {
                    LanTransportClient.sendClipboard(host, 47777, secret, txt)
                }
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
        var host = prefs.getString("host", "").orEmpty()

        when (intent?.action) {
            Intent.ACTION_SEND -> {
                val sharedText = intent.getStringExtra(Intent.EXTRA_TEXT)
                @Suppress("DEPRECATION")
                val uri = intent.getParcelableExtra<Uri>(Intent.EXTRA_STREAM)
                val mime = intent.type.orEmpty()
                CoroutineScope(Dispatchers.IO).launch {
                    if (host.isEmpty()) {
                        host = LanTransportClient.discoverWindowsHost(this@ShareReceiverActivity, secret)?.first.orEmpty()
                        if (host.isNotEmpty()) prefs.edit().putString("host", host).apply()
                    }
                    if (host.isNotEmpty()) {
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
                    }
                    runOnUiThread { finish() }
                }
            }
            else -> finish()
        }
    }
}

object LanTransportClient {
    fun discoverWindowsHost(context: Context, secret: String): Pair<String, String>? {
        val roomHash = CryptoEngine.roomHashHex(secret)
        val wifi = context.applicationContext.getSystemService(Context.WIFI_SERVICE) as? WifiManager
        val lock = wifi?.createMulticastLock("airbridge-discovery")?.apply {
            setReferenceCounted(false)
            acquire()
        }
        return try {
            val probe = JSONObject()
                .put("type", "discover")
                .put("device_name", Build.MODEL ?: "Android")
                .put("platform", "android")
                .put("port", 47777)
                .put("room_hash", roomHash)
                .toString()
                .toByteArray()

            DatagramSocket(null).use { sock ->
                sock.reuseAddress = true
                sock.broadcast = true
                sock.soTimeout = 3500
                sock.bind(java.net.InetSocketAddress(47776))

                // Send active UDP broadcast + subnet directed broadcasts + multicast probe
                val targets = mutableSetOf("255.255.255.255", "239.255.77.77")
                runCatching {
                    NetworkInterface.getNetworkInterfaces()?.toList()?.forEach { nif ->
                        if (nif.isUp && !nif.isLoopback) {
                            nif.interfaceAddresses.forEach { ia ->
                                if (ia.address is Inet4Address && ia.broadcast != null) {
                                    targets.add(ia.broadcast.hostAddress ?: "")
                                }
                            }
                        }
                    }
                }
                targets.filter { it.isNotBlank() }.forEach { addr ->
                    runCatching {
                        sock.send(DatagramPacket(probe, probe.size, InetAddress.getByName(addr), 47776))
                    }
                }

                val deadline = System.currentTimeMillis() + 3500
                val buf = ByteArray(2048)
                while (System.currentTimeMillis() < deadline) {
                    val pkt = DatagramPacket(buf, buf.size)
                    sock.receive(pkt)
                    val json = JSONObject(String(pkt.data, 0, pkt.length, Charsets.UTF_8))
                    if (json.optString("room_hash") == roomHash && json.optString("platform") == "windows") {
                        val ip = json.optString("addr").ifBlank { pkt.address.hostAddress.orEmpty() }
                        val name = json.optString("device_name", "Windows-PC")
                        if (ip.isNotBlank()) return Pair(ip, name)
                    }
                }
                null
            }
        } catch (_: Exception) {
            null
        } finally {
            runCatching { lock?.release() }
        }
    }

    fun sendClipboard(host: String, port: Int, secret: String, text: String): Boolean = runCatching {
        val key = CryptoEngine.deriveRoomKey(secret)
        val frame = CryptoEngine.sealFrame(key, CryptoEngine.TYPE_CLIP_TEXT, text.toByteArray(Charsets.UTF_8))
        Socket().use { sock ->
            sock.connect(java.net.InetSocketAddress(host, port), 3500)
            sock.getOutputStream().write(frame)
        }
        true
    }.getOrDefault(false)

    fun sendImage(host: String, port: Int, secret: String, pngBytes: ByteArray): Boolean = runCatching {
        val key = CryptoEngine.deriveRoomKey(secret)
        val frame = CryptoEngine.sealFrame(key, CryptoEngine.TYPE_CLIP_IMAGE, pngBytes)
        Socket().use { sock ->
            sock.connect(java.net.InetSocketAddress(host, port), 5000)
            sock.getOutputStream().write(frame)
        }
        true
    }.getOrDefault(false)

    fun sendFile(host: String, port: Int, secret: String, name: String, data: ByteArray): Boolean = runCatching {
        val key = CryptoEngine.deriveRoomKey(secret)
        val metaJson = JSONObject().put("name", name).put("size", data.size).put("sha256", "").toString()
        val metaFrame = CryptoEngine.sealFrame(key, CryptoEngine.TYPE_FILE_META, metaJson.toByteArray())
        val dataFrame = CryptoEngine.sealFrame(key, CryptoEngine.TYPE_FILE_DATA, data)
        Socket().use { sock ->
            sock.connect(java.net.InetSocketAddress(host, port), 5000)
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
}
