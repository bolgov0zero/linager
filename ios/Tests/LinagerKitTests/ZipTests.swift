import Testing
@testable import LinagerKit

struct ZipTests {
    @Test func namesOfArchivesAndFolders() {
        #expect(Zip.isArchive("a.ZIP"))
        #expect(!Zip.isArchive(".zip"))
        #expect(Zip.folder(of: "site.backup.zip") == "site.backup")
        #expect(Zip.offered([("report.txt", false)], in: "/root", taken: []) == "report.zip")
        #expect(Zip.offered([(".env", false)], in: "/root", taken: []) == ".env.zip")
        #expect(Zip.offered([("v1.2", true)], in: "/root", taken: ["v1.2.zip"]) == "v1.2 (2).zip")
        #expect(Zip.offered([("a", false), ("b", false)], in: "/var/www", taken: []) == "www.zip")
        #expect(Zip.offered([("a", false), ("b", false)], in: "/", taken: []) == "archive.zip")
    }

    @Test func linesOfTheAnswer() throws {
        #expect(try ArchiveLine.read(#"{"done":1,"total":4}"#).fraction == 0.25)
        let last = try ArchiveLine.read(#"{"done":4,"total":4,"ok":true,"name":"site","skipped":2}"#)
        #expect(last.ok == true)
        #expect(last.name == "site")
        #expect(throws: (any Error).self) { try ArchiveLine.read("<html>") }
    }
}
