// Reuse the exact Embed SAPI entry point used by php-wasm.
#include "document.c"
#include <time.h>
static int64_t now(void) {
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return (int64_t)t.tv_sec * 1000000000 + t.tv_nsec;
}
int main(int argc, char **argv) {
    if (argc != 2) return 2;
    int n = atoi(argv[1]);
    char *source = malloc((16 << 20) + 3);
    if (!source) return 2;
    memcpy(source, "?>", 2);
    size_t len = fread(source + 2, 1, 16 << 20, stdin);
    if (!feof(stdin)) return 2;
    source[len + 2] = 0;
    int64_t start = 0;
    for (int i = 0; i <= n; i++) {
        if (i == 1) start = now();
        uint64_t handle = php_wasm_new();
        if (!handle) return 1;
        unsigned size;
        const char *response = php_wasm_eval(handle, source, &size);
        uint32_t status;
        memcpy(&status, response, 4);
        if (status || logged || size != 8 + written) {
            fwrite(errors, 1, logged, stderr);
            return 1;
        }
        fwrite(response + 8, 1, written, stdout);
        response = php_wasm_close(handle, &size);
        memcpy(&status, response, 4);
        if (status || size != 8) return 1;
    }
    fprintf(stderr, "%lld\n", (long long)(now() - start));
    free(source);
    return 0;
}
