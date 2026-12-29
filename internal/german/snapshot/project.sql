-- Run beside the four inputs listed in openspec/specs/source-evaluation/evidence.md.
-- The two text files are the unmodified UTF-8 members of the GV100AD archives.
CREATE MACRO checked_digest(file_path, expected) AS (
    SELECT CASE WHEN sha256(content) = expected THEN expected
                ELSE error('Unexpected release: ' || filename) END
    FROM read_blob(file_path)
);

CREATE MACRO municipalities(file_path, digest) AS TABLE
    WITH numbered AS (
        SELECT row_number() OVER () AS line_number, raw
        FROM read_csv(file_path, header = false, columns = {'raw': 'VARCHAR'},
                      delim = '\t', quote = '', parallel = false)
    )
    SELECT 'gv100ad' AS source, digest AS revision,
           strftime(strptime(substr(raw, 3, 8), '%Y%m%d'), '%Y-%m-%d') AS observed,
           line_number AS locator, substr(raw, 11, 8) AS code,
           trim(substr(raw, 23, 50)) AS name
    FROM numbered
    WHERE starts_with(raw, '60') AND substr(raw, 123, 2) NOT IN ('65', '66');

CREATE MACRO divisions(file_path, digest, snapshot) AS TABLE
    SELECT 'geonames' AS source, digest AS revision, snapshot AS observed,
           "0" AS locator, "13" AS code, "1" AS name
    FROM read_parquet(file_path)
    WHERE "8" = 'DE' AND "7" = 'ADM4';

SET VARIABLE gv24 = checked_digest('2024.txt', '4f2dde0dc8c6305e64572b1ae7ccd27fde18566131ff04009454a252b362188a');
SET VARIABLE geo25 = checked_digest('23_03_2025.parquet', '753d3af7b796837e3c0d3fdb5988ff85cabdf639b6ab63bea035c0dda8bcdfb0');
SET VARIABLE gv26 = checked_digest('2026.txt', 'c48fc7a1832e4a9a2216ac0ac087036a9471ddde60d0534f8766e952e5157b89');
SET VARIABLE geo26 = checked_digest('03_12_2026.parquet', '105818394c11d299b30affbb115e20c9cc6981ee4d10d832a5cdb2e1f07cde70');

COPY (
    FROM municipalities('2024.txt', getvariable('gv24'))
    UNION ALL FROM divisions('23_03_2025.parquet', getvariable('geo25'), '2025-03-23')
    ORDER BY code, source, locator
) TO 'earlier.csv' (HEADER);

CREATE TEMP TABLE later AS
    FROM municipalities('2026.txt', getvariable('gv26'))
    UNION ALL FROM divisions('03_12_2026.parquet', getvariable('geo26'), '2026-12-03');

COPY (FROM later ORDER BY code, source, locator) TO 'later.csv' (HEADER);
COPY (
    FROM later WHERE code IN ('09162000', '16071056', '16071038', '16071055', '06415000')
    ORDER BY code, source, locator
) TO 'sample.csv' (HEADER);

-- Keep every populated-place row for the coverage and exclusion checks.
COPY (
    SELECT "0" AS locator, "7" AS feature, "1" AS name, "4" AS latitude, "5" AS longitude
    FROM read_parquet('03_12_2026.parquet')
    WHERE "8" = 'DE' AND "6" = 'P'
    ORDER BY "0"
) TO 'populated.csv' (HEADER);
