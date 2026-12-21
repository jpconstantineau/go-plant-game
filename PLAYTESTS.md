# Playtest log

## M1 · Windows 11 Pro

Ryzen 7 5700G, 32 GB system memory, RTX 5060 Ti 16 GB installed, driver 610.88. Go 1.26.2 and Wails 3.1.0. Tested the production-tagged app with a test-only WebView2 automation connection and isolated files on an existing Windows account.

- Created and switched between two shell saves, made a standalone copy and restored paused. Verified one writer per save. Simulated disk-full and lost acknowledgement at the persistence boundary. Corrupted the latest payload and tested recovery, retry, duplicate protection and newer-format rejection.
- Verified inclusive event ordering, pause edits, a 15-minute break, stale action rejection, reload and clock gaps. Compared 1×, 10× and 60× histories. The event ordering test uses synthetic events until live shipments arrive in M2.
- Inspected reference equipment and selected a floor cell. Tested orbit, wall toggle, overhead, pan, zoom and reset. Forced WebGL context failure on reload and verified the saved hall remained accessible.
- Followed worker 500, returned to full view and sampled 20 clicks. At 275 simulated seconds, every person matched headless replay including the duty history digest. Across 282 frame intervals, median 16.7 ms, p95 17.0 ms. Pointer release to next animation callback p95 16.4 ms. About 58.6 simulated seconds per second including UI overhead at 60×. Each full JSON snapshot was about 73.5 kB at a nominal 150 ms interval. A dropped view update is replaced by the next full snapshot.
- First run found the test driver generated invalid pointer capture events. Switched to native browser input and enforced JavaScript error checks. The forced graphics failure logs a Three.js error by design. The Wails runtime probes an absent optional custom.js.
- This small geometry set uses repeated equipment and walking routes. Full snapshots and per-frame shadow rendering are early costs to remeasure. Production, collisions, realistic movement, and the combined 1080p acceptance benchmark remain later work.
