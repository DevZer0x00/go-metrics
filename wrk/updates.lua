local ffi = require("ffi")

ffi.cdef [[
// --- zlib ---
typedef struct z_stream_s {
    const unsigned char *next_in;
    unsigned int avail_in;
    unsigned long total_in;
    unsigned char *next_out;
    unsigned int avail_out;
    unsigned long total_out;
    const char *msg;
    void *state;
    void *zalloc;
    void *zfree;
    void *opaque;
    int data_type;
    unsigned long adler;
    unsigned long reserved;
} z_stream;

int deflateInit2_(z_stream *strm, int level, int method, int windowBits,
                  int memLevel, int strategy, const char *version, int stream_size);
int deflate(z_stream *strm, int flush);
int deflateEnd(z_stream *strm);
unsigned long compressBound(unsigned long sourceLen);

// --- OpenSSL libcrypto (HMAC-SHA256) ---
typedef struct evp_md_st EVP_MD;
const EVP_MD *EVP_sha256(void);
unsigned char *HMAC(const EVP_MD *evp_md, const void *key, int key_len,
                    const unsigned char *d, size_t n, unsigned char *md,
                    unsigned int *md_len);
]]

local function load_lib(candidates)
    for _, name in ipairs(candidates) do
        local ok, lib = pcall(ffi.load, name)
        if ok then
            return lib
        end
    end
    error("Не удалось загрузить библиотеку. Проверены: " .. table.concat(candidates, ", "))
end

local zlib = ffi.load("z")
local crypto = load_lib({ "crypto", "libcrypto.so.3", "libcrypto.so.1.1", "libcrypto.so.1.0.0", "libcrypto.dylib", })

-- По умолчанию пусто: если не передать ключ после --, подписи не будет
local secret_key = ""
-- true = подписывать сжатые gzip-байты (если HMAC middleware стоит перед gzip middleware)
-- false = подписывать исходный JSON (если gzip распаковывается раньше проверки подписи)
local sign_compressed = true

local function gzip_compress(input)
    local input_len = #input
    local max_out_len = tonumber(zlib.compressBound(input_len)) + 32
    local out_buf = ffi.new("unsigned char[?]", max_out_len)

    local strm = ffi.new("z_stream")
    strm.next_in = ffi.cast("const unsigned char *", input)
    strm.avail_in = input_len
    strm.next_out = out_buf
    strm.avail_out = max_out_len

    local ret = zlib.deflateInit2_(strm, 6, 8, 31, 8, 0, "1.2.11", ffi.sizeof("z_stream"))
    assert(ret == 0, "deflateInit2_ failed: " .. ret)

    ret = zlib.deflate(strm, 4) -- Z_FINISH
    assert(ret == 1, "deflate failed: " .. ret)

    local compressed = ffi.string(out_buf, strm.total_out)
    zlib.deflateEnd(strm)
    return compressed
end

local function hmac_sha256_hex(key, data)
    local md = ffi.new("unsigned char[32]")
    local md_len = ffi.new("unsigned int[1]")
    crypto.HMAC(
    crypto.EVP_sha256(),
    key,
    #key,
    ffi.cast("const unsigned char *", data),
    #data,
    md,
    md_len
    )

    local hex = {}
    for i = 0, tonumber(md_len[0]) - 1 do
        hex[i + 1] = string.format("%02x", md[i])
    end
    return table.concat(hex)
end

local metrics = {
    { id = "PollCount", type = "counter" },
    { id = "MSpanSys", type = "gauge" },
    { id = "PauseTotalNs", type = "gauge" },
    { id = "StackSys", type = "gauge" },
    { id = "TotalMemory", type = "gauge" },
    { id = "CPUutilization1", type = "gauge" },
    { id = "CPUutilization6", type = "gauge" },
    { id = "CPUutilization13", type = "gauge" },
    { id = "Alloc", type = "gauge" },
    { id = "HeapIdle", type = "gauge" },
    { id = "MCacheSys", type = "gauge" },
    { id = "CPUutilization11", type = "gauge" },
    { id = "CPUutilization16", type = "gauge" },
    { id = "HeapObjects", type = "gauge" },
    { id = "LastGC", type = "gauge" },
    { id = "MCacheInuse", type = "gauge" },
    { id = "NumForcedGC", type = "gauge" },
    { id = "StackInuse", type = "gauge" },
    { id = "GCSys", type = "gauge" },
    { id = "HeapAlloc", type = "gauge" },
    { id = "MSpanInuse", type = "gauge" },
    { id = "TotalAlloc", type = "gauge" },
    { id = "CPUutilization4", type = "gauge" },
    { id = "CPUutilization9", type = "gauge" },
    { id = "CPUutilization14", type = "gauge" },
    { id = "CPUutilization15", type = "gauge" },
    { id = "RandomValue", type = "gauge" },
    { id = "HeapInuse", type = "gauge" },
    { id = "NextGC", type = "gauge" },
    { id = "Sys", type = "gauge" },
    { id = "CPUutilization3", type = "gauge" },
    { id = "CPUutilization8", type = "gauge" },
    { id = "CPUutilization12", type = "gauge" },
    { id = "NumGC", type = "gauge" },
    { id = "FreeMemory", type = "gauge" },
    { id = "CPUutilization2", type = "gauge" },
    { id = "BuckHashSys", type = "gauge" },
    { id = "HeapReleased", type = "gauge" },
    { id = "CPUutilization7", type = "gauge" },
    { id = "Frees", type = "gauge" },
    { id = "Mallocs", type = "gauge" },
    { id = "OtherSys", type = "gauge" },
    { id = "CPUutilization5", type = "gauge" },
    { id = "CPUutilization10", type = "gauge" },
    { id = "GCCPUFraction", type = "gauge" },
    { id = "HeapSys", type = "gauge" },
    { id = "Lookups", type = "gauge" }
}

local requests = {}
local pool_size = 1000
local idx = 0

local function build_request()
    local items = {}
    for i, m in ipairs(metrics) do
        if m.type == "counter" then
            local delta = math.random(1, 100)
            items[i] = string.format('{"id":"%s","type":"counter","delta":%d}', m.id, delta)
        else
            local value = math.random() * 1000000
            items[i] = string.format('{"id":"%s","type":"gauge","value":%.6f}', m.id, value)
        end
    end

    local json_str = "[" .. table.concat(items, ",") .. "]"
    local body = gzip_compress(json_str)

    local req_headers = {
        ["Content-Type"] = "application/json",
        ["Content-Encoding"] = "gzip"
    }

    -- Добавляем заголовок HashSHA256 только если ключ не пустой
    if secret_key ~= nil and secret_key ~= "" then
        local data_to_sign = sign_compressed and body or json_str
        req_headers["HashSHA256"] = hmac_sha256_hex(secret_key, data_to_sign)
    end

    return wrk.format("POST", nil, req_headers, body)
end

function init(args)
    if args[1] ~= nil then
        secret_key = args[1]
    end

    math.randomseed(os.time() + tonumber(tostring({}):match("0x(%x+)"), 16))
    for i = 1, pool_size do
        requests[i] = build_request()
    end
end

function request()
    idx = idx + 1
    if idx > pool_size then
        idx = 1
    end
    return requests[idx]
end