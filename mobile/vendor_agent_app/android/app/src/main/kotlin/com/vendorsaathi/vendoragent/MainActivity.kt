package com.vendorsaathi.vendoragent

import android.Manifest
import android.content.pm.PackageManager
import android.location.Location
import android.location.LocationListener
import android.location.LocationManager
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    private var pending: MethodChannel.Result? = null
    private val handler = Handler(Looper.getMainLooper())
    private var listener: LocationListener? = null
    private var timeout: Runnable? = null

    override fun onPause() {
        if (pending != null) finishRequest(null, "Location collection paused")
        super.onPause()
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "vendorsaathi/foreground_location")
            .setMethodCallHandler { call, result ->
                if (call.method != "getCurrentLocation") { result.notImplemented(); return@setMethodCallHandler }
                if (pending != null) { result.error("BUSY", "Location request already active", null); return@setMethodCallHandler }
                pending = result
                if (checkSelfPermission(Manifest.permission.ACCESS_FINE_LOCATION) != PackageManager.PERMISSION_GRANTED &&
                    checkSelfPermission(Manifest.permission.ACCESS_COARSE_LOCATION) != PackageManager.PERMISSION_GRANTED) {
                    requestPermissions(arrayOf(Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION), 401)
                } else requestLocation()
            }
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode == 401) {
            if (grantResults.any { it == PackageManager.PERMISSION_GRANTED }) requestLocation()
            else finishRequest(null, "Location permission denied")
        }
    }

    private fun requestLocation() {
        val manager = getSystemService(LOCATION_SERVICE) as LocationManager
        val provider = when {
            manager.isProviderEnabled(LocationManager.GPS_PROVIDER) -> LocationManager.GPS_PROVIDER
            manager.isProviderEnabled(LocationManager.NETWORK_PROVIDER) -> LocationManager.NETWORK_PROVIDER
            else -> { finishRequest(null, "Location service is disabled"); return }
        }
        val currentListener = object : LocationListener {
            override fun onLocationChanged(location: Location) { finishRequest(location, null) }
            override fun onStatusChanged(provider: String?, status: Int, extras: Bundle?) {}
            override fun onProviderEnabled(provider: String) {}
            override fun onProviderDisabled(provider: String) { finishRequest(null, "Location service is disabled") }
        }
        listener = currentListener
        try {
            @Suppress("MissingPermission")
            manager.requestSingleUpdate(provider, currentListener, Looper.getMainLooper())
            val task = Runnable { finishRequest(null, "Location timed out") }
            timeout = task
            handler.postDelayed(task, 12000)
        } catch (error: SecurityException) { finishRequest(null, "Location permission denied") }
    }

    private fun finishRequest(location: Location?, error: String?) {
        timeout?.let { handler.removeCallbacks(it) }; timeout = null
        listener?.let { (getSystemService(LOCATION_SERVICE) as LocationManager).removeUpdates(it) }; listener = null
        val result = pending ?: return
        pending = null
        if (location != null) result.success(mapOf("lat" to location.latitude, "lon" to location.longitude, "accuracy_meters" to location.accuracy.toDouble()))
        else result.error("LOCATION_UNAVAILABLE", error ?: "Location unavailable", null)
    }
}
