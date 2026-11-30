package dev.mygo

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.media.MediaMetadata
import android.media.session.MediaSession
import android.media.session.PlaybackState
import android.os.Build
import android.os.IBinder
import android.os.PowerManager
import org.json.JSONObject

class BgPlayService : Service() {
    companion object {
        const val CHANNEL_ID = "mygo_music_playback"
        const val NOTIFICATION_ID = 1001
        const val ACTION_UPDATE = "dev.mygo.bgplay.UPDATE"
        const val ACTION_CMD = "dev.mygo.bgplay.CMD"
        const val EXTRA_PLAYING = "playing"
        const val EXTRA_TITLE = "title"
        const val EXTRA_ARTIST = "artist"
        const val EXTRA_POS_MS = "posMs"
        const val EXTRA_DUR_MS = "durMs"
        const val EXTRA_CMD = "cmd"

        @Volatile
        var onCommand: ((String) -> Unit)? = null
    }

    private var wakeLock: PowerManager.WakeLock? = null
    private var mediaSession: MediaSession? = null

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onCreate() {
        super.onCreate()
        ensureChannel()
        initMediaSession()
    }

    private fun initMediaSession() {
        val session = MediaSession(this, "MyGoMusic")
        session.setCallback(object : MediaSession.Callback() {
            override fun onPlay() {
                onCommand?.invoke("play")
            }

            override fun onPause() {
                onCommand?.invoke("pause")
            }

            override fun onSkipToNext() {
                onCommand?.invoke("next")
            }

            override fun onSkipToPrevious() {
                onCommand?.invoke("prev")
            }

            override fun onStop() {
                onCommand?.invoke("pause")
            }
        })
        session.isActive = true
        mediaSession = session
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_CMD) {
            val cmd = intent.getStringExtra(EXTRA_CMD)
            if (!cmd.isNullOrEmpty()) {
                onCommand?.invoke(cmd)
            }
            return START_STICKY
        }

        val playing = intent?.getBooleanExtra(EXTRA_PLAYING, false) ?: false
        val title = intent?.getStringExtra(EXTRA_TITLE)?.takeIf { it.isNotBlank() } ?: "MyGo Music"
        val artist = intent?.getStringExtra(EXTRA_ARTIST) ?: ""
        val posMs = intent?.getLongExtra(EXTRA_POS_MS, 0L) ?: 0L
        val durMs = intent?.getLongExtra(EXTRA_DUR_MS, 0L) ?: 0L

        updateMediaSession(playing, title, artist, posMs, durMs)
        val notification = buildNotification(playing, title, artist)

        if (playing) {
            acquireWakeLock()
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                startForeground(NOTIFICATION_ID, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK)
            } else {
                startForeground(NOTIFICATION_ID, notification)
            }
        } else {
            releaseWakeLock()
            val nm = getSystemService(NotificationManager::class.java)
            nm?.notify(NOTIFICATION_ID, notification)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
                stopForeground(STOP_FOREGROUND_DETACH)
            } else {
                @Suppress("DEPRECATION")
                stopForeground(false)
            }
        }
        return START_STICKY
    }

    private fun updateMediaSession(playing: Boolean, title: String, artist: String, posMs: Long, durMs: Long) {
        val session = mediaSession ?: return
        val meta = MediaMetadata.Builder()
            .putString(MediaMetadata.METADATA_KEY_TITLE, title)
            .putString(MediaMetadata.METADATA_KEY_ARTIST, artist)
        if (durMs > 0) {
            meta.putLong(MediaMetadata.METADATA_KEY_DURATION, durMs)
        }
        session.setMetadata(meta.build())

        val actions = PlaybackState.ACTION_PLAY or
            PlaybackState.ACTION_PAUSE or
            PlaybackState.ACTION_PLAY_PAUSE or
            PlaybackState.ACTION_SKIP_TO_NEXT or
            PlaybackState.ACTION_SKIP_TO_PREVIOUS or
            PlaybackState.ACTION_STOP
        val state = if (playing) PlaybackState.STATE_PLAYING else PlaybackState.STATE_PAUSED
        val speed = if (playing) 1.0f else 0.0f
        session.setPlaybackState(
            PlaybackState.Builder()
                .setActions(actions)
                .setState(state, posMs, speed)
                .build()
        )
    }

    override fun onDestroy() {
        releaseWakeLock()
        mediaSession?.isActive = false
        mediaSession?.release()
        mediaSession = null
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
            stopForeground(STOP_FOREGROUND_REMOVE)
        } else {
            @Suppress("DEPRECATION")
            stopForeground(true)
        }
        super.onDestroy()
    }

    private fun acquireWakeLock() {
        if (wakeLock?.isHeld == true) return
        val pm = getSystemService(Context.POWER_SERVICE) as? PowerManager ?: return
        wakeLock = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "MyGoMusic::BgPlay").apply {
            setReferenceCounted(false)
            acquire()
        }
    }

    private fun releaseWakeLock() {
        try {
            if (wakeLock?.isHeld == true) {
                wakeLock?.release()
            }
        } catch (_: Throwable) {
        }
        wakeLock = null
    }

    private fun ensureChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val nm = getSystemService(NotificationManager::class.java) ?: return
            if (nm.getNotificationChannel(CHANNEL_ID) == null) {
                val ch = NotificationChannel(
                    CHANNEL_ID,
                    "Music Playback",
                    NotificationManager.IMPORTANCE_LOW
                ).apply {
                    setShowBadge(false)
                    setSound(null, null)
                    lockscreenVisibility = Notification.VISIBILITY_PUBLIC
                }
                nm.createNotificationChannel(ch)
            }
        }
    }

    private fun cmdPendingIntent(cmd: String, reqCode: Int): PendingIntent {
        val intent = Intent(this, BgPlayService::class.java).apply {
            action = ACTION_CMD
            putExtra(EXTRA_CMD, cmd)
        }
        val piFlags = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        } else {
            PendingIntent.FLAG_UPDATE_CURRENT
        }
        return PendingIntent.getService(this, reqCode, intent, piFlags)
    }

    private fun buildNotification(playing: Boolean, title: String, artist: String): Notification {
        val launchIntent = packageManager.getLaunchIntentForPackage(packageName)?.apply {
            flags = Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP
        }
        val piFlags = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        } else {
            PendingIntent.FLAG_UPDATE_CURRENT
        }
        val contentIntent = launchIntent?.let { PendingIntent.getActivity(this, 0, it, piFlags) }

        val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            Notification.Builder(this, CHANNEL_ID)
        } else {
            @Suppress("DEPRECATION")
            Notification.Builder(this)
        }

        val prevAction = Notification.Action.Builder(
            android.R.drawable.ic_media_previous,
            "Previous",
            cmdPendingIntent("prev", 1)
        ).build()
        val toggleAction = Notification.Action.Builder(
            if (playing) android.R.drawable.ic_media_pause else android.R.drawable.ic_media_play,
            if (playing) "Pause" else "Play",
            cmdPendingIntent(if (playing) "pause" else "play", 2)
        ).build()
        val nextAction = Notification.Action.Builder(
            android.R.drawable.ic_media_next,
            "Next",
            cmdPendingIntent("next", 3)
        ).build()

        val style = Notification.MediaStyle()
            .setShowActionsInCompactView(0, 1, 2)
        mediaSession?.sessionToken?.let { style.setMediaSession(it) }

        builder.setContentTitle(title)
            .setContentText(artist)
            .setSmallIcon(applicationInfo.icon)
            .setVisibility(Notification.VISIBILITY_PUBLIC)
            .setOngoing(playing)
            .setOnlyAlertOnce(true)
            .addAction(prevAction)
            .addAction(toggleAction)
            .addAction(nextAction)
            .setStyle(style)
        if (contentIntent != null) {
            builder.setContentIntent(contentIntent)
        }
        return builder.build()
    }
}

class BgPlayPlugin : MyGoPlugin {
    init {
        BgPlayService.onCommand = { cmd ->
            PluginHost.emit("bgplay", "command", JSONObject().put("action", cmd))
        }
        enableHighRefreshRate()
    }

    private fun enableHighRefreshRate() {
        val activity = PluginHost.activity ?: return
        activity.runOnUiThread {
            try {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
                    val display = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
                        activity.display
                    } else {
                        @Suppress("DEPRECATION")
                        activity.windowManager.defaultDisplay
                    } ?: return@runOnUiThread
                    val current = display.mode
                    val best = display.supportedModes
                        .filter { it.physicalWidth == current.physicalWidth && it.physicalHeight == current.physicalHeight }
                        .maxByOrNull { it.refreshRate }
                    if (best != null && best.modeId != current.modeId) {
                        val lp = activity.window.attributes
                        lp.preferredDisplayModeId = best.modeId
                        activity.window.attributes = lp
                    }
                }
            } catch (_: Throwable) {
            }
        }
    }

    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        val ctx = PluginHost.activity?.applicationContext
        if (ctx == null) {
            reply.success(null)
            return
        }
        when (method) {
            "highRefresh" -> {
                enableHighRefreshRate()
                reply.success(null)
            }
            "update" -> {
                val hasTrack = args.optBoolean("hasTrack", false)
                val playing = args.optBoolean("playing", false)
                val title = args.optString("title", "")
                val artist = args.optString("artist", "")
                val posMs = args.optLong("posMs", 0L)
                val durMs = args.optLong("durMs", 0L)
                try {
                    val intent = Intent(ctx, BgPlayService::class.java).apply {
                        action = BgPlayService.ACTION_UPDATE
                        putExtra(BgPlayService.EXTRA_PLAYING, playing)
                        putExtra(BgPlayService.EXTRA_TITLE, title)
                        putExtra(BgPlayService.EXTRA_ARTIST, artist)
                        putExtra(BgPlayService.EXTRA_POS_MS, posMs)
                        putExtra(BgPlayService.EXTRA_DUR_MS, durMs)
                    }
                    if (!hasTrack) {
                        ctx.stopService(intent)
                    } else if (playing && Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                        ctx.startForegroundService(intent)
                    } else {
                        ctx.startService(intent)
                    }
                    reply.success(null)
                } catch (e: Throwable) {
                    reply.failure(PluginFailure("BgPlayError", e.message ?: "failed"))
                }
            }
            else -> reply.failure(PluginFailure("NoMethod", method))
        }
    }
}
