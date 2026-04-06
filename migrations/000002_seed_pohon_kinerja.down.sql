-- Hapus dari target (untuk berjaga-jaga jika ON DELETE CASCADE tidak aktif)
DELETE FROM target
WHERE indikator_id IN (
    SELECT id FROM indikator
    WHERE indikator IN (
        'Persentase kemantapan jalan provinsi',
        'Indeks Aksesibilitas Jalan',
        'Ketersediaan Jalan Provinsi',
        'Persentase panjang jalan dalam kondisi baik',
        'Tingkat kemantapan jalan provinsi wilayah sasaran',
        'Persentase jalan provinsi di Wilayah I yang ditangani',
        'Panjang jalan di Wilayah I yang dipelihara secara rutin',
        'Panjang jalan yang dilakukan tambal sulam (patching)'
    )
);

-- Hapus dari indikator
DELETE FROM indikator
WHERE indikator IN (
        'Persentase kemantapan jalan provinsi',
        'Indeks Aksesibilitas Jalan',
        'Ketersediaan Jalan Provinsi',
        'Persentase panjang jalan dalam kondisi baik',
        'Tingkat kemantapan jalan provinsi wilayah sasaran',
        'Persentase jalan provinsi di Wilayah I yang ditangani',
        'Panjang jalan di Wilayah I yang dipelihara secara rutin',
        'Panjang jalan yang dilakukan tambal sulam (patching)'
);

-- Hapus pohon level 7 → 0
DELETE FROM pohon_kinerja
WHERE tahun = 2024
  AND nama_pohon IN (
    'Pemeliharaan Rutin Ruas Jalan Provinsi Wilayah I',
    'Pemeliharaan Rutin Jalan Provinsi Wilayah I',
    'Pelaksanaan Pemeliharaan Jalan Wilayah I',
    'Meningkatkan Kondisi Mantap Jalan Provinsi',
    'Pemeliharaan Berkala Jalan',
    'Pemeliharaan dan Rehabilitasi Jalan',
    'Peningkatan Kualitas Jalan Provinsi',
    'Infrastruktur Jalan'
  );
