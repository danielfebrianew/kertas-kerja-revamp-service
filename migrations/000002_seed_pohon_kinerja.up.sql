-- LEVEL 0 : TEMATIK
WITH tematik AS (
    INSERT INTO pohon_kinerja (
        parent_id, nama_pohon, keterangan, tahun,
        jenis_pohon, level_pohon, kode_pemda, status
    )
    VALUES (
        NULL,
        'Infrastruktur Jalan',
        'Tema pembangunan infrastruktur jalan provinsi',
        2024,
        'TEMATIK',
        0,
        '1.01',
        'draft'
    )
    RETURNING id
),
ind_tematik AS (
    INSERT INTO indikator (pohon_kinerja_id, indikator, keterangan, tahun)
    SELECT id, 'Persentase kemantapan jalan provinsi', 'Indikator kinerja Tematik', 2024 FROM tematik
    RETURNING id
),
tgt_tematik AS (
    INSERT INTO target (indikator_id, nilai, satuan, tahun)
    SELECT id, 75.0, '%', 2024 FROM ind_tematik
    RETURNING id
),

-- LEVEL 1 : SUB_TEMATIK
sub_tematik AS (
    INSERT INTO pohon_kinerja (
        parent_id, nama_pohon, keterangan, tahun,
        jenis_pohon, level_pohon, kode_pemda, status
    )
    SELECT id, 'Peningkatan Kualitas Jalan Provinsi', 'Sub tema peningkatan kualitas jalan', 2024, 'SUB_TEMATIK', 1, '1.01', 'draft' FROM tematik
    RETURNING id
),
ind_sub_tematik AS (
    INSERT INTO indikator (pohon_kinerja_id, indikator, keterangan, tahun)
    SELECT id, 'Indeks Aksesibilitas Jalan', 'Indikator kinerja Sub Tematik', 2024 FROM sub_tematik
    RETURNING id
),
tgt_sub_tematik AS (
    INSERT INTO target (indikator_id, nilai, satuan, tahun)
    SELECT id, 80.5, 'Indeks', 2024 FROM ind_sub_tematik
    RETURNING id
),

-- LEVEL 2 : SUB_SUB_TEMATIK
sub_sub_tematik AS (
    INSERT INTO pohon_kinerja (
        parent_id, nama_pohon, keterangan, tahun,
        jenis_pohon, level_pohon, kode_pemda, status
    )
    SELECT id, 'Pemeliharaan dan Rehabilitasi Jalan', 'Fokus pada perawatan jalan', 2024, 'SUB_SUB_TEMATIK', 2, '1.01', 'draft' FROM sub_tematik
    RETURNING id
),
ind_sub_sub_tematik AS (
    INSERT INTO indikator (pohon_kinerja_id, indikator, keterangan, tahun)
    SELECT id, 'Ketersediaan Jalan Provinsi', 'Indikator kinerja Sub-sub Tematik', 2024 FROM sub_sub_tematik
    RETURNING id
),
tgt_sub_sub_tematik AS (
    INSERT INTO target (indikator_id, nilai, satuan, tahun)
    SELECT id, 100.0, '%', 2024 FROM ind_sub_sub_tematik
    RETURNING id
),

-- LEVEL 3 : SUPER_SUB_TEMATIK
super_sub AS (
    INSERT INTO pohon_kinerja (
        parent_id, nama_pohon, keterangan, tahun,
        jenis_pohon, level_pohon, kode_pemda, status
    )
    SELECT id, 'Pemeliharaan Berkala Jalan', 'Pemeliharaan rutin dan berkala', 2024, 'SUPER_SUB_TEMATIK', 3, '1.01', 'draft' FROM sub_sub_tematik
    RETURNING id
),
ind_super_sub AS (
    INSERT INTO indikator (pohon_kinerja_id, indikator, keterangan, tahun)
    SELECT id, 'Persentase panjang jalan dalam kondisi baik', 'Indikator kinerja Super Sub Tematik', 2024 FROM super_sub
    RETURNING id
),
tgt_super_sub AS (
    INSERT INTO target (indikator_id, nilai, satuan, tahun)
    SELECT id, 65.0, '%', 2024 FROM ind_super_sub
    RETURNING id
),

-- LEVEL 4 : STRATEGIC_OPD
strategic_opd AS (
    INSERT INTO pohon_kinerja (
        parent_id, nama_pohon, keterangan, tahun,
        jenis_pohon, level_pohon,
        kode_opd, kode_pemda, status
    )
    SELECT id, 'Meningkatkan Kondisi Mantap Jalan Provinsi', 'Sasaran strategis OPD', 2024, 'STRATEGIC_OPD', 4, '1.01.0.00.0.00.01.0001', '1.01', 'draft' FROM super_sub
    RETURNING id
),
ind_str_opd AS (
    INSERT INTO indikator (pohon_kinerja_id, indikator, keterangan, tahun)
    SELECT id, 'Tingkat kemantapan jalan provinsi wilayah sasaran', 'Indikator kinerja Strategic OPD', 2024 FROM strategic_opd
    RETURNING id
),
tgt_str_opd AS (
    INSERT INTO target (indikator_id, nilai, satuan, tahun)
    SELECT id, 75.0, '%', 2024 FROM ind_str_opd
    RETURNING id
),

-- LEVEL 5 : TACTICAL_OPD
tactical_opd AS (
    INSERT INTO pohon_kinerja (
        parent_id, nama_pohon, keterangan, tahun,
        jenis_pohon, level_pohon,
        kode_opd, kode_pemda, status
    )
    SELECT id, 'Pelaksanaan Pemeliharaan Jalan Wilayah I', 'Program teknis OPD', 2024, 'TACTICAL_OPD', 5, '1.01.0.00.0.00.01.0001', '1.01', 'draft' FROM strategic_opd
    RETURNING id
),
ind_tac_opd AS (
    INSERT INTO indikator (pohon_kinerja_id, indikator, keterangan, tahun)
    SELECT id, 'Persentase jalan provinsi di Wilayah I yang ditangani', 'Indikator kinerja Tactical OPD', 2024 FROM tactical_opd
    RETURNING id
),
tgt_tac_opd AS (
    INSERT INTO target (indikator_id, nilai, satuan, tahun)
    SELECT id, 100.0, '%', 2024 FROM ind_tac_opd
    RETURNING id
),

-- LEVEL 6 : OPERATIONAL_OPD
operational_opd AS (
    INSERT INTO pohon_kinerja (
        parent_id, nama_pohon, keterangan, tahun,
        jenis_pohon, level_pohon,
        kode_opd, kode_pemda, status
    )
    SELECT id, 'Pemeliharaan Rutin Jalan Provinsi Wilayah I', 'Kegiatan operasional OPD', 2024, 'OPERATIONAL_OPD', 6, '1.01.0.00.0.00.01.0001', '1.01', 'draft' FROM tactical_opd
    RETURNING id
),
ind_oper_opd AS (
    INSERT INTO indikator (pohon_kinerja_id, indikator, keterangan, tahun)
    SELECT id, 'Panjang jalan di Wilayah I yang dipelihara secara rutin', 'Indikator kinerja Operational OPD', 2024 FROM operational_opd
    RETURNING id
),
tgt_oper_opd AS (
    INSERT INTO target (indikator_id, nilai, satuan, tahun)
    SELECT id, 150.0, 'Km', 2024 FROM ind_oper_opd
    RETURNING id
),

-- LEVEL 7 : OPERATIONAL_N
operational_n AS (
    INSERT INTO pohon_kinerja (
        parent_id, nama_pohon, keterangan, tahun,
        jenis_pohon, level_pohon,
        kode_opd, kode_pemda, status
    )
    SELECT id, 'Pemeliharaan Rutin Ruas Jalan Provinsi Wilayah I', 'Aktivitas spesifik pemeliharaan periodik dan rutin', 2024, 'OPERATIONAL_N', 7, '1.01.0.00.0.00.01.0001', '1.01', 'draft' FROM operational_opd
    RETURNING id
),
ind_oper_n AS (
    INSERT INTO indikator (pohon_kinerja_id, indikator, keterangan, tahun)
    SELECT id, 'Panjang jalan yang dilakukan tambal sulam (patching)', 'Target teknis lapangan', 2024 FROM operational_n
    RETURNING id
)

-- Target untuk indikator Level 7
INSERT INTO target (
    indikator_id, nilai, satuan, tahun
)
SELECT id, 15.5, 'Km', 2024 FROM ind_oper_n;
