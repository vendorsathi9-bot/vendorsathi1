-- VendorSaathi: repair demo product image references.
--
-- The demo seed originally generated small placeholder WebP files and stored
-- keys such as supplied/product/tomatoes.webp in products.image_key. The
-- approved owner-supplied photographs were published to the public bucket as
-- supplied/product/product-*.webp, but the seeded product rows were never
-- updated, so the customer catalogue rendered flat generated graphics instead
-- of the real photographs.
--
-- Deterministic and idempotent: only the 15 demo products with a matching
-- supplied asset are changed, and only while their current key is still a
-- generated placeholder under supplied/product/. Vendor uploads
-- (products/<vendor-uuid>/...) are never touched.

BEGIN;

UPDATE products AS p
SET image_key = v.image_key,
    updated_at = NOW()
FROM (VALUES
    ('8119c2e3-c055-51ee-b3b5-4540aae8146a'::uuid, 'supplied/product/product-tomato.webp'),
    ('8929bccc-c339-5ea3-ab70-af289fbabe54'::uuid, 'supplied/product/product-onion.webp'),
    ('b015cedf-6364-50d2-9d71-1326f05139c7'::uuid, 'supplied/product/product-banana.webp'),
    ('31b6fcf3-4d0f-5270-9e73-35cabd45a5a3'::uuid, 'supplied/product/product-apple.webp'),
    ('4ed1edd5-0c06-58d8-8814-9cc312043069'::uuid, 'supplied/product/product-rice.webp'),
    ('bd9a3db0-0b6a-5edd-b3cb-4b0aa48bb858'::uuid, 'supplied/product/product-wheat-flour.webp'),
    ('170a0870-3cf9-5f5e-97a1-ab2e51156df5'::uuid, 'supplied/product/product-milk.webp'),
    ('da1460f6-b064-5621-affd-054ec0081b4f'::uuid, 'supplied/product/product-curd.webp'),
    ('6180aff6-1206-501d-a0df-d4f8d7ff9e7c'::uuid, 'supplied/product/product-biscuits.webp'),
    ('3b41b701-fa81-5598-b7da-09ddaad420a3'::uuid, 'supplied/product/product-namkeen.webp'),
    ('34334101-a406-5ede-95db-e0696dfa4317'::uuid, 'supplied/product/product-soap.webp'),
    ('c9dc1963-08c0-5f4b-8b93-4c489c2b3982'::uuid, 'supplied/product/product-detergent.webp'),
    ('4cd42d7a-13d0-5fc9-8763-1d33dfeed9fa'::uuid, 'supplied/product/product-carrot.webp'),
    ('88dc1d49-fc11-587e-ab92-8a404f7fbae1'::uuid, 'supplied/product/product-toor-dal.webp'),
    ('26271680-7650-5dc3-b23d-2620b1d63b0d'::uuid, 'supplied/product/product-mango.webp')
) AS v(id, image_key)
WHERE p.id = v.id
  AND p.image_key IS DISTINCT FROM v.image_key
  AND p.image_key LIKE 'supplied/product/%'
  AND p.image_key NOT LIKE 'supplied/product/product-%';

COMMIT;
