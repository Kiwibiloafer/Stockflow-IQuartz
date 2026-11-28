-- StockFlow development/demo seed data
-- Idempotent: skips already-present SKUs and only inserts demo movements when stock_movements is empty.

INSERT INTO products (sku, name, price, stock, is_active, created_at, updated_at)
VALUES
    ('KB-MECH-01',  'Mechanical Keyboard TKL',               850000,  25, TRUE,  NOW() - INTERVAL '30 days', NOW() - INTERVAL '2 hours'),
    ('MS-WRL-02',   'Wireless Ergonomic Mouse',              320000,  40, TRUE,  NOW() - INTERVAL '28 days', NOW() - INTERVAL '5 hours'),
    ('MON-27Q-03',  '27" QHD IPS Monitor',                  3450000,   8, TRUE,  NOW() - INTERVAL '25 days', NOW() - INTERVAL '1 day'),
    ('HUB-USBC-04', 'USB-C 7-in-1 Docking Hub',              475000,   6, TRUE,  NOW() - INTERVAL '20 days', NOW() - INTERVAL '30 minutes'),
    ('CAB-HDMI-05', 'Braided HDMI 2.1 Cable 2m',             125000,  65, TRUE,  NOW() - INTERVAL '20 days', NOW() - INTERVAL '3 days'),
    ('SSD-NVME-06', 'NVMe M.2 SSD 1TB',                     1290000,  14, TRUE,  NOW() - INTERVAL '18 days', NOW() - INTERVAL '6 hours'),
    ('RAM-DDR5-07', 'DDR5 SO-DIMM 16GB 5600MHz',             780000,   4, TRUE,  NOW() - INTERVAL '16 days', NOW() - INTERVAL '12 hours'),
    ('CAM-1080-08', 'Full HD Conference Webcam',             540000,  19, TRUE,  NOW() - INTERVAL '15 days', NOW() - INTERVAL '2 days'),
    ('HDS-ANC-09',  'Noise Cancelling Headset',             1150000,  10, TRUE,  NOW() - INTERVAL '14 days', NOW() - INTERVAL '4 hours'),
    ('STD-LAP-10',  'Aluminum Laptop Stand',                 265000,  32, TRUE,  NOW() - INTERVAL '12 days', NOW() - INTERVAL '5 days'),
    ('PRT-THM-11',  'Thermal Shipping Label Printer',       1650000,   3, TRUE,  NOW() - INTERVAL '10 days', NOW() - INTERVAL '45 minutes'),
    ('LBL-ROLL-12', 'Direct Thermal Label Roll 100x150mm',    85000,   0, TRUE,  NOW() - INTERVAL '3 days',  NOW() - INTERVAL '3 days'),
    ('VGA-ADP-13',  'Legacy VGA to DVI Adapter',              95000,  15, FALSE, NOW() - INTERVAL '60 days', NOW() - INTERVAL '14 days'),
    ('DVD-EXT-14',  'External USB DVD Writer (Discontinued)', 310000,  2, FALSE, NOW() - INTERVAL '90 days', NOW() - INTERVAL '90 days')
ON CONFLICT (sku) DO NOTHING;

-- Insert representative stock movement history for seeded items (leaving LBL-ROLL-12 and DVD-EXT-14 with no movements).
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM stock_movements LIMIT 1) THEN
        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 30, 'Initial warehouse receiving', NOW() - INTERVAL '10 days'
        FROM products WHERE sku = 'KB-MECH-01';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'out', 5, 'Internal fulfillment batch #101', NOW() - INTERVAL '2 hours'
        FROM products WHERE sku = 'KB-MECH-01';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 40, 'Supplier restock PO-2026-014', NOW() - INTERVAL '5 hours'
        FROM products WHERE sku = 'MS-WRL-02';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 10, 'Initial warehouse receiving', NOW() - INTERVAL '7 days'
        FROM products WHERE sku = 'MON-27Q-03';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'out', 2, 'Display showroom transfer', NOW() - INTERVAL '1 day'
        FROM products WHERE sku = 'MON-27Q-03';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 12, 'Supplier delivery PO-2026-019', NOW() - INTERVAL '4 days'
        FROM products WHERE sku = 'HUB-USBC-04';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'out', 6, 'B2B kit assembly dispatch', NOW() - INTERVAL '30 minutes'
        FROM products WHERE sku = 'HUB-USBC-04';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 65, 'Bulk cable replenishment', NOW() - INTERVAL '3 days'
        FROM products WHERE sku = 'CAB-HDMI-05';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 14, 'Supplier restock PO-2026-021', NOW() - INTERVAL '6 hours'
        FROM products WHERE sku = 'SSD-NVME-06';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 8, 'Initial stock intake', NOW() - INTERVAL '5 days'
        FROM products WHERE sku = 'RAM-DDR5-07';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'out', 4, 'Workstation upgrade allocation', NOW() - INTERVAL '12 hours'
        FROM products WHERE sku = 'RAM-DDR5-07';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 19, 'Initial stock intake', NOW() - INTERVAL '2 days'
        FROM products WHERE sku = 'CAM-1080-08';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 15, 'Initial stock intake', NOW() - INTERVAL '6 days'
        FROM products WHERE sku = 'HDS-ANC-09';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'out', 5, 'Team onboarding shipment', NOW() - INTERVAL '4 hours'
        FROM products WHERE sku = 'HDS-ANC-09';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 32, 'Warehouse intake', NOW() - INTERVAL '5 days'
        FROM products WHERE sku = 'STD-LAP-10';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 5, 'Equipment delivery', NOW() - INTERVAL '8 days'
        FROM products WHERE sku = 'PRT-THM-11';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'out', 2, 'Packing station deployment', NOW() - INTERVAL '45 minutes'
        FROM products WHERE sku = 'PRT-THM-11';

        INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', 15, 'Archived inventory count', NOW() - INTERVAL '14 days'
        FROM products WHERE sku = 'VGA-ADP-13';
    END IF;
END $$;
