// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package com.hxpt.ptpatronus

import android.accessibilityservice.AccessibilityService
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.os.Build
import android.util.Log
import android.view.accessibility.AccessibilityEvent
import android.view.accessibility.AccessibilityNodeInfo

/**
 * 仅 debug 构建：把 Android 无障碍框架实际拿到的节点树打到 logcat。
 *
 * 存在的理由：`uiautomator dump` 不导出 hintText 字段，而 Flutter 把
 * Semantics 的 label 映射成 TextView 的 hintText（见
 * engine/.../AccessibilityBridge.java:1071）。用 uiautomator 判定「输入框
 * 没有可访问名」会误报。这个服务读的是 TalkBack 同源的
 * AccessibilityNodeInfo，能拿到 hintText，用于区分「真缺陷」和「工具盲区」。
 */
class A11yProbeService : AccessibilityService() {
    private var receiver: BroadcastReceiver? = null

    // 由广播按需触发，而不是每次窗口内容变化都打印：审查要的是「某一屏的
    // 稳定快照」，事件驱动会产出大量中间态噪声，也会淹没 logcat 缓冲区。
    override fun onServiceConnected() {
        super.onServiceConnected()
        if (receiver != null) return
        val r = object : BroadcastReceiver() {
            override fun onReceive(context: Context?, intent: Intent?) {
                dumpNow(intent?.getStringExtra("label") ?: "screen")
            }
        }
        receiver = r
        val filter = IntentFilter(ACTION_DUMP)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            registerReceiver(r, filter, Context.RECEIVER_EXPORTED)
        } else {
            @Suppress("UnspecifiedRegisterReceiverFlag")
            registerReceiver(r, filter)
        }
        Log.i(TAG, "probe ready")
    }

    override fun onDestroy() {
        receiver?.let { runCatching { unregisterReceiver(it) } }
        receiver = null
        super.onDestroy()
    }

    private fun dumpNow(label: String) {
        val root = rootInActiveWindow
        if (root == null) {
            Log.i(TAG, "=== DUMP label=$label pkg=<none> ===")
            Log.i(TAG, "=== END ===")
            return
        }
        Log.i(TAG, "=== DUMP label=$label pkg=${root.packageName} ===")
        walk(root, 0, null)
        Log.i(TAG, "=== END ===")
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent?) = Unit

    /**
     * [viewport] = 最近一层可滚动祖先的屏幕矩形。
     *
     * 只报尺寸不够：滚动容器里露出一半的卡片，无障碍树的 bounds 只有可见部分，
     * 拿它量尺寸会把「正常卡片滚到边缘」误判成「命中区过小」。带上视口边界，
     * 审查工具才能区分「控件本身太小」与「只是被裁切」。
     */
    private fun walk(node: AccessibilityNodeInfo, depth: Int, viewport: android.graphics.Rect?) {
        val cls = node.className?.toString()?.substringAfterLast('.') ?: "?"
        val text = node.text?.toString() ?: ""
        val desc = node.contentDescription?.toString() ?: ""
        val hint = if (android.os.Build.VERSION.SDK_INT >= 26) {
            node.hintText?.toString() ?: ""
        } else ""
        val rect = android.graphics.Rect()
        node.getBoundsInScreen(rect)
        val inner = if (node.isScrollable) rect else viewport
        Log.i(
            TAG,
            " ".repeat(depth) + "cls=$cls text=" + q(text) + " desc=" + q(desc) +
                " hint=" + q(hint) + " checkable=${node.isCheckable}" +
                " checked=${node.isChecked} clickable=${node.isClickable}" +
                // 带左上角坐标：只看尺寸无法区分「按钮本身只有 34dp」和
                // 「按钮被滚动视口裁到只剩 34dp 可见」，后者不是缺陷。
                " bounds=${rect.left},${rect.top},${rect.width()},${rect.height()}" +
                " viewport=${viewport?.let { "${it.top},${it.bottom}" } ?: "-"}",
        )
        for (i in 0 until node.childCount) {
            val child = node.getChild(i) ?: continue
            walk(child, depth + 1, inner)
        }
    }

    private fun q(s: String) = "\"" + s.replace("\n", "\\n") + "\""

    override fun onInterrupt() {}

    companion object {
        const val TAG = "A11YPROBE"
        const val ACTION_DUMP = "com.hxpt.ptpatronus.A11Y_DUMP"
    }
}
