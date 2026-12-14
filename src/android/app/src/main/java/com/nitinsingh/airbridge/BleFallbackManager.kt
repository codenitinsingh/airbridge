package com.nitinsingh.airbridge

import android.annotation.SuppressLint
import android.bluetooth.BluetoothAdapter
import android.bluetooth.BluetoothManager
import android.bluetooth.le.AdvertiseCallback
import android.bluetooth.le.AdvertiseData
import android.bluetooth.le.AdvertiseSettings
import android.content.Context
import android.os.ParcelUuid
import java.util.UUID

/**
 * BLE / RFCOMM fallback coordinator when Wi-Fi AP isolation blocks LAN multicast.
 */
class BleFallbackManager(private val context: Context) {
    companion object {
        val SERVICE_UUID: UUID = UUID.fromString("7A6F0001-9B1E-4C2D-8A11-414952425249")
        val RFCOMM_SPP_UUID: UUID = UUID.fromString("00001101-0000-1000-8000-00805F9B34FB")
    }

    private val adapter: BluetoothAdapter?
        get() = (context.getSystemService(Context.BLUETOOTH_SERVICE) as? BluetoothManager)?.adapter

    @SuppressLint("MissingPermission")
    fun startBlePresence(roomHashPrefix: ByteArray, onState: (String) -> Unit) {
        val advertiser = adapter?.bluetoothLeAdvertiser ?: run {
            onState("BLE advertiser unavailable")
            return
        }
        val settings = AdvertiseSettings.Builder()
            .setAdvertiseMode(AdvertiseSettings.ADVERTISE_MODE_LOW_POWER)
            .setTxPowerLevel(AdvertiseSettings.ADVERTISE_TX_POWER_MEDIUM)
            .setConnectable(true)
            .build()
        val data = AdvertiseData.Builder()
            .addServiceUuid(ParcelUuid(SERVICE_UUID))
            .addServiceData(ParcelUuid(SERVICE_UUID), roomHashPrefix.take(8).toByteArray())
            .build()

        advertiser.startAdvertising(settings, data, object : AdvertiseCallback() {
            override fun onStartSuccess(settingsInEffect: AdvertiseSettings?) {
                onState("BLE fallback active")
            }

            override fun onStartFailure(errorCode: Int) {
                onState("BLE fallback error: $errorCode")
            }
        })
    }
}
