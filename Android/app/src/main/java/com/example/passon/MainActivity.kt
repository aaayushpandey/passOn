package com.example.passon

import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.example.passon.ui.theme.PassOnTheme
import java.io.File
import java.io.FileOutputStream
import java.net.Socket
import java.nio.ByteBuffer
import java.nio.ByteOrder
import kotlin.concurrent.thread
import android.provider.Settings
import android.os.Build
import android.os.Environment

val Background = Color(0xFFF8F8F6)
val AccentColor = Color(0xFF222222)
val SubtleGray = Color(0xFFE8E8E4)
val MutedText = Color(0xFF888884)

class MainActivity : ComponentActivity() {

    private val pickAndSendFiles = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult()
    ) { result ->
        if (result.resultCode == RESULT_OK) {
            val uris = mutableListOf<android.net.Uri>()
            val data = result.data
            if (data?.clipData != null) {
                val count = data.clipData!!.itemCount
                for (i in 0 until count) uris.add(data.clipData!!.getItemAt(i).uri)
            } else if (data?.data != null) {
                uris.add(data.data!!)
            }
            if (uris.isNotEmpty()) thread { sendFiles(uris) }
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        // add this in onCreate before anything else
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            if (!Environment.isExternalStorageManager()) {
                val intent = Intent(Settings.ACTION_MANAGE_ALL_FILES_ACCESS_PERMISSION)
                startActivity(intent)
            }
        }
        super.onCreate(savedInstanceState)
        setContent {
            PassOnTheme {
                var status by remember { mutableStateOf("") }

                Column(
                    modifier = Modifier
                        .fillMaxSize()
                        .background(Background)
                        .padding(32.dp),
                    horizontalAlignment = Alignment.CenterHorizontally
                ) {

                    Spacer(modifier = Modifier.height(64.dp))

                    Text(
                        text = "PassOn",
                        fontSize = 42.sp,
                        fontWeight = FontWeight.Bold,
                        color = AccentColor,
                        textAlign = TextAlign.Center
                    )

                    Spacer(modifier = Modifier.weight(1f))

                    // send button
                    Button(
                        onClick = {
                            val intent = Intent(Intent.ACTION_GET_CONTENT).apply {
                                type = "*/*"
                                putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true)
                            }
                            pickAndSendFiles.launch(intent)
                        },
                        colors = ButtonDefaults.buttonColors(containerColor = AccentColor),
                        shape = RoundedCornerShape(14.dp),
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(56.dp)
                    ) {
                        Text("Send", fontSize = 16.sp, color = Color.White, fontWeight = FontWeight.Medium)
                    }

                    Spacer(modifier = Modifier.height(12.dp))

                    // receive button
                    Button(
                        onClick = {
                            status = "Waiting..."
                            thread { receiveFiles(onStatus = { status = it }) }
                        },
                        colors = ButtonDefaults.buttonColors(containerColor = SubtleGray),
                        shape = RoundedCornerShape(14.dp),
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(56.dp)
                    ) {
                        Text("Receive", fontSize = 16.sp, color = AccentColor, fontWeight = FontWeight.Medium)
                    }

                    Spacer(modifier = Modifier.height(24.dp))

                    // status
                    if (status.isNotEmpty()) {
                        Text(
                            text = status,
                            fontSize = 13.sp,
                            color = MutedText,
                            textAlign = TextAlign.Center
                        )
                    }

                    Spacer(modifier = Modifier.height(32.dp))
                }
            }
        }
    }

    private fun sendFiles(uris: List<android.net.Uri>) {
        try {
            Socket("192.168.18.5", 9000).use { socket ->
                val output = socket.getOutputStream()
                output.write(byteArrayOf(0))
                output.write(
                    ByteBuffer.allocate(4).order(ByteOrder.BIG_ENDIAN).putInt(uris.size).array()
                )

                for (uri in uris) {
                    val fileName = getFileName(uri) ?: "unknown_file"
                    val fileNameBytes = fileName.toByteArray(Charsets.UTF_8)

                    // get size first without reading all into memory
                    val fileSize = contentResolver.openInputStream(uri)?.use { it.available().toLong() }
                        ?: continue

                    output.write(ByteBuffer.allocate(4).order(ByteOrder.BIG_ENDIAN).putInt(fileNameBytes.size).array())
                    output.write(fileNameBytes)
                    output.write(ByteBuffer.allocate(8).order(ByteOrder.BIG_ENDIAN).putLong(fileSize).array())

                    // stream directly instead of loading into memory
                    contentResolver.openInputStream(uri)?.use { input ->
                        val buffer = ByteArray(4096)
                        var n: Int
                        while (input.read(buffer).also { n = it } != -1) {
                            output.write(buffer, 0, n)
                        }
                    }
                }
                output.flush()
            }
        } catch (e: Exception) {
            e.printStackTrace()
        }
    }

    private fun receiveFiles(onStatus: (String) -> Unit = {}) {
        try {
            Socket("192.168.18.5", 9000).use { socket ->
                val input = socket.getInputStream()
                val output = socket.getOutputStream()
                output.write(byteArrayOf(1))
                output.flush()

                val countBytes = ByteArray(4)
                input.read(countBytes)
                val fileCount = ByteBuffer.wrap(countBytes).order(ByteOrder.BIG_ENDIAN).int
                onStatus("Receiving $fileCount file(s)...")

                val downloadsDir = File(
                    android.os.Environment.getExternalStorageDirectory(),
                    "PassOn"
                ).also { if (!it.exists()) it.mkdirs() }

                repeat(fileCount) { i ->
                    val nameLenBytes = ByteArray(4)
                    input.read(nameLenBytes)
                    val nameLen = ByteBuffer.wrap(nameLenBytes).order(ByteOrder.BIG_ENDIAN).int
                    val nameBytes = ByteArray(nameLen)
                    input.read(nameBytes)
                    val fileName = String(nameBytes, Charsets.UTF_8)

                    val sizeBuf = ByteArray(8)
                    input.read(sizeBuf)
                    val fileSize = ByteBuffer.wrap(sizeBuf).order(ByteOrder.BIG_ENDIAN).long

                    val outFile = File(downloadsDir, fileName)
                    FileOutputStream(outFile).use { fileOut ->
                        val buffer = ByteArray(4096)
                        var received = 0L
                        while (received < fileSize) {
                            val n = input.read(buffer, 0, minOf(buffer.size.toLong(), fileSize - received).toInt())
                            if (n == -1) break
                            fileOut.write(buffer, 0, n)
                            received += n
                        }
                    }
                    onStatus("Received ${i + 1}/$fileCount: $fileName")
                }
                onStatus("✓ Done")
            }
        } catch (e: Exception) {
            onStatus("Error: ${e.message}")
        }
    }

    private fun getFileName(uri: android.net.Uri): String? {
        contentResolver.query(uri, null, null, null, null)?.use {
            if (it.moveToFirst()) {
                val index = it.getColumnIndex(android.provider.OpenableColumns.DISPLAY_NAME)
                if (index != -1) return it.getString(index)
            }
        }
        return uri.lastPathSegment
    }
}