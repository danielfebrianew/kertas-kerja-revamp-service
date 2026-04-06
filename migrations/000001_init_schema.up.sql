CREATE TABLE IF NOT EXISTS pohon_kinerja (
    id          BIGSERIAL PRIMARY KEY,
    parent_id   BIGINT REFERENCES pohon_kinerja(id) ON DELETE CASCADE,
    nama_pohon  VARCHAR NOT NULL,
    keterangan  TEXT,
    tahun       INT NOT NULL,
    jenis_pohon VARCHAR NOT NULL,
    level_pohon INT NOT NULL,
    kode_opd    VARCHAR,
    kode_pemda  VARCHAR,
    status      VARCHAR DEFAULT 'DRAFT'
);

CREATE TABLE IF NOT EXISTS indikator (
    id               BIGSERIAL PRIMARY KEY,
    pohon_kinerja_id BIGINT NOT NULL REFERENCES pohon_kinerja(id) ON DELETE CASCADE,
    indikator        VARCHAR NOT NULL,
    keterangan       TEXT,
    tahun            INT NOT NULL
);

CREATE TABLE IF NOT EXISTS target (
    id           BIGSERIAL PRIMARY KEY,
    indikator_id BIGINT NOT NULL REFERENCES indikator(id) ON DELETE CASCADE,
    nilai        DOUBLE PRECISION NOT NULL,
    satuan       VARCHAR,
    tahun        INT NOT NULL
);
