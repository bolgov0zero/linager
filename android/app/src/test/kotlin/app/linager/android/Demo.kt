package app.linager.android

import app.linager.android.core.*

/** The servers of the mockup (ios/App/Demo/DemoAPI.swift): the data of the tests of the lists. */
object Demo {
    const val AGENT_VERSION = "1.6.0-beta.6"

    private fun card(
        id: String, os: String, folder: Long, address: String, sample: Sample?, online: Boolean = true,
    ) = ServerCard(id, id, address, os, AGENT_VERSION, online, null, sample, folder)

    private const val DEBIAN13 = "Debian GNU/Linux 13 (trixie)"
    private const val DEBIAN12 = "Debian GNU/Linux 12 (bookworm)"

    val cards = listOf(
        card("web-01", DEBIAN13, 2, "10.0.2.11", Sample(34.0, 61.0)),
        card("web-02", DEBIAN13, 2, "10.0.2.12", Sample(28.0, 57.0, rxBps = 900_000.0, txBps = 300_000.0, updates = 3)),
        card("web-03", "Ubuntu 24.04.1 LTS", 2, "10.0.2.13", Sample(93.0, 78.0, rxBps = 4_800_000.0, txBps = 2_100_000.0, failedServices = 2)),
        card("db-01", DEBIAN12, 3, "10.0.3.21", Sample(41.0, 84.0, 91.0, 600_000.0, 200_000.0, updates = 14, securityUpdates = 2, imageUpdates = 6)),
        card("db-02", DEBIAN12, 3, "10.0.3.22", Sample(22.0, 66.0, rebootRequired = true)),
        card("stage-app", "Ubuntu 22.04.5 LTS", 4, "10.0.4.31", Sample(12.0, 38.0, imageUpdates = 2)),
        card("stage-ci", "Ubuntu 26.04 LTS", 4, "10.0.4.32", Sample(57.0, 72.0, updates = 12, securityUpdates = 2, imageUpdates = 2)),
        card("pi-gate", DEBIAN12, 5, "192.168.1.2", Sample(9.0, 31.0)),
        card("nas", DEBIAN12, 5, "192.168.1.5", null, online = false),
        card("alfa-erp", "Windows Server 2019 Standard", 7, "10.0.7.41", Sample(46.0, 69.0)),
        card("alfa-rdp", "Windows 11 Pro", 7, "10.0.7.45", Sample(18.0, 44.0)),
        card("beta-api", "Ubuntu 24.04.1 LTS", 8, "10.0.8.51", null, online = false),
        card("beta-db", DEBIAN12, 8, "10.0.8.52", Sample(15.0, 52.0, updates = 8, securityUpdates = 2)),
    )

    val folders = listOf(
        Folder(1, "Production"), Folder(2, "Веб-кластер", 1), Folder(3, "Базы данных", 1), Folder(4, "Staging"),
        Folder(5, "Дом"), Folder(6, "Клиенты"), Folder(7, "Альфа", 6), Folder(8, "Бета", 6),
    )

}
