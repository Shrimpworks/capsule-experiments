#ifndef C519_CLOCK_H
#define C519_CLOCK_H
#include <stdint.h>
#include <stdbool.h>
typedef struct {
    uint32_t numer, denom;
    uint64_t watermark;
    bool failed;
} Clock;

bool clock_init(Clock *, uint32_t, uint32_t);
bool continuous_init(Clock *);
uint64_t continuous_tick(void);
bool sample_tick(Clock *, uint64_t);
// -1 before, 0 exactly at, 1 beyond, 2 invalid.
int elapsed(const Clock *, uint64_t, uint64_t, uint32_t);
bool deadline(const Clock *, uint64_t, uint32_t, uint64_t *);
#endif
