#ifndef C519_PROTOCOL_H
#define C519_PROTOCOL_H
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <sys/types.h>

typedef struct { uint8_t bytes[397]; } Request;
typedef struct { uint8_t bytes[98]; } Reply;
typedef struct { uint8_t bytes[395]; } Record;
typedef struct { uint8_t bytes[57]; } Cancel;
typedef struct { uint8_t bytes[240]; } Bindings;
typedef struct {
    uint8_t operation[16], candidate[68], kind;
    uint64_t generation;
} Fields;

bool c519_request(Request *, const Bindings *, const Fields *);
bool c519_decode(Request *, const Bindings *, const uint8_t *, size_t);
bool c519_record(Record *, const Bindings *, const Request *);
bool c519_reply(Reply *, const Bindings *, const Request *, uint8_t);
bool c519_cancel(Cancel *, const Bindings *);
bool c519_identity(uint8_t [32], const uint8_t [16], uint32_t, uint64_t,
                   uint64_t, const uint8_t [32]);

// Separate control-owned object. No worker entry point receives it.
typedef struct {
    Bindings frozen;
    Request pending;
    uint8_t last, runner[32], operation[16], generation;
    bool active, closed, confirmed, cancelled;
} Control;
bool c519_begin(Control *, const uint8_t *, size_t);
bool c519_expire_preparation(Control *);
bool c519_settle(Control *, const uint8_t *, size_t);
bool c519_cancel_once(Control *, const uint8_t *, size_t);

// Fixed frame assembly. Feed at most the remaining bytes. Zero input is EOF.
typedef struct { uint8_t bytes[397]; size_t used, goal; bool failed; } Reader;
bool c519_feed(Reader *, size_t, const uint8_t *, size_t);
typedef ssize_t (*WriteOnce)(int, const void *, size_t);
bool c519_write(WriteOnce, int, long, const uint8_t *, size_t);

// Bind on the sole storage thread before preparation. D3 provides the
// worker-local observation hook. It never receives a control object.
typedef bool (*Observe)(uint8_t, uint8_t, unsigned);
bool c519_bind(int, const Bindings *, uint8_t, uint8_t, unsigned, Observe);
bool c519_worker(const uint8_t *, size_t, Reply *);
#endif
