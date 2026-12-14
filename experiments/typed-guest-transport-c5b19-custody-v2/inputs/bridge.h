#ifndef C519_BRIDGE_H
#define C519_BRIDGE_H
#include "protocol.h"
// The only Go export. The two fixed objects are copied across the boundary.
extern int BridgeApply(Request *, Reply *);
// Private worker effects. No caller-selected path or control descriptor.
const Bindings *c519_context(void);
int c519_owner(void);
int c519_create(void);
int c519_put(const uint8_t *);
int c519_sync(void);
int c519_close(void);
int c519_rename(void);
int c519_syncdir(void);
int c519_edge(uint8_t, uint8_t);
#endif
