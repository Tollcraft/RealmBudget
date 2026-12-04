// The sample realm with deliberate cost problems. It is a fixture for
// realmbudget and is not deployed.
//
// Not compiled yet. TODO(ROADMAP 1.11): write the realm itself once gnodev can
// call it. On 2026-12-04 an examples workspace root and the repo root with
// -extra-root both loaded the module, then every call failed with
// "unexpected node with location ...:0:0" and gnodev logged
// "invalid gno package; type check failed".
package samplebad

// TODO: unbounded loop and a growing map, so RB001 and RB004 both hit.
