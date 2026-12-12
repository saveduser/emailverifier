#include <stdio.h>
#include <string.h>

#include "libverifier.h"

int main(void) {
    /* Empty batch must return valid JSON. */
    char *empty = VerifyBatch("[]");
    if (empty == NULL || strcmp(empty, "[]") != 0) {
        fprintf(stderr, "empty batch returned %s\n", empty ? empty : "(null)");
        return 1;
    }
    FreeCString(empty);

    /* Invalid syntax is a definitive failure, no DNS needed. */
    if (Verify("not-an-email") != 0) {
        fprintf(stderr, "invalid syntax did not map to 0\n");
        return 2;
    }

    /* Malformed JSON must not crash and must return valid JSON. */
    char *bad = VerifyBatch("not json");
    if (bad == NULL || strcmp(bad, "[]") != 0) {
        fprintf(stderr, "malformed JSON returned %s\n", bad ? bad : "(null)");
        return 3;
    }
    FreeCString(bad);

    /* Nil pointers must not panic. */
    if (Verify(NULL) != -1) {
        fprintf(stderr, "Verify(NULL) did not map to -1\n");
        return 4;
    }
    char *nil_batch = VerifyBatch(NULL);
    if (nil_batch == NULL || strcmp(nil_batch, "[]") != 0) {
        fprintf(stderr, "VerifyBatch(NULL) returned %s\n", nil_batch ? nil_batch : "(null)");
        return 5;
    }
    FreeCString(nil_batch);

    /* VerifyBatchWithOptions handles valid options, NULL options, and malformed options. */
    char *with_opts = VerifyBatchWithOptions("[\"bad\"]", "{\"workers\":2,\"maxRetries\":0}");
    if (with_opts == NULL || strstr(with_opts, "invalid_syntax") == NULL) {
        fprintf(stderr, "VerifyBatchWithOptions returned %s\n", with_opts ? with_opts : "(null)");
        return 6;
    }
    FreeCString(with_opts);

    char *bad_opts = VerifyBatchWithOptions("[\"bad\"]", "not json");
    if (bad_opts == NULL || strcmp(bad_opts, "[]") != 0) {
        fprintf(stderr, "VerifyBatchWithOptions malformed options returned %s\n", bad_opts ? bad_opts : "(null)");
        return 7;
    }
    FreeCString(bad_opts);

    FreeCString(NULL);
    FreeResult(NULL);

    printf("cgo smoke ok\n");
    return 0;
}
