package com.reach.mobile.sdk

import kotlin.test.Test
import kotlin.test.assertTrue
import kotlin.test.assertEquals
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json

class ReachClientTest {
    @Test
    fun runRequestPreservesCapabilitiesAndTier() {
        for (tier in listOf("free", "pro")) {
            val request = RunCreateRequest(listOf("read_file", "quoted\"capability"), tier)
            val encoded = Json.encodeToString(request)
            assertEquals(request, Json.decodeFromString<RunCreateRequest>(encoded))
            assertTrue(encoded.contains("\"plan_tier\":\"$tier\""))
        }
    }

    @Test
    fun smokeInstantiation() {
        val client = ReachClient("http://localhost:8080")
        assertTrue(client.toString().isNotEmpty())
    }
}
