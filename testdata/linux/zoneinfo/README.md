# Zeitzonen für die Tests der Ortszeit (Etappe 56)

TZif-Dateien aus tzdata 2026f (gemeinfrei, <https://www.iana.org/time-zones>),
übernommen aus `/usr/share/zoneinfo` von Debian 13: `Europe/Berlin`,
`America/New_York`, `Australia/Lord_Howe` (Sommerzeit 30 Minuten) und
`Asia/Kolkata` (ohne Sommerzeit), jeweils Version 2 mit Fußzeile.
`Berlin.v1` ist der Teil von Version 1 aus `Europe/Berlin` (32-Bit-Zeiten,
ohne Fußzeile, Versionsbyte 0). `TestLinux64LocalTime` (`linux64_test.go`)
vergleicht die Ortszeit der Programme mit dem Paket `time` von Go.
