#include "peer.h"
#include <string.h>

// One record per synthetic serial, physically separate from Session.
bool consume(Register *book,const uint8_t request[32],bool confirmed) {
    if (!book || book->spent || !request) return false;
    book->spent=true;
    memcpy(book->request,request,32);
    return confirmed;
}
