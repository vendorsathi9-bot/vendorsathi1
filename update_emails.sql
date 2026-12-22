-- Email rename update for all 27 VendorSaathi demo accounts
-- This updates both auth_identities.provider_email and users.email

-- Step 1: Update auth_identities.provider_email
UPDATE auth_identities SET provider_email = 
  CASE provider_email
    WHEN 'customer.new@vendorsaathi.test' THEN 'aarav.nair@vendorsaathi.test'
    WHEN 'customer.emptycart@vendorsaathi.test' THEN 'diya.sharma@vendorsaathi.test'
    WHEN 'customer.cart@vendorsaathi.test' THEN 'kabir.singh@vendorsaathi.test'
    WHEN 'customer.active@vendorsaathi.test' THEN 'meera.iyer@vendorsaathi.test'
    WHEN 'customer.completed@vendorsaathi.test' THEN 'rohan.patil@vendorsaathi.test'
    WHEN 'customer.cancelled@vendorsaathi.test' THEN 'sana.khan@vendorsaathi.test'
    WHEN 'customer.pendingpayment@vendorsaathi.test' THEN 'ishaan.verma@vendorsaathi.test'
    WHEN 'customer.paid@vendorsaathi.test' THEN 'ananya.rao@vendorsaathi.test'
    WHEN 'customer.failedpayment@vendorsaathi.test' THEN 'vivaan.joshi@vendorsaathi.test'
    WHEN 'customer.udhaar@vendorsaathi.test' THEN 'pooja.kulkarni@vendorsaathi.test'
    WHEN 'customer.udhaarzero@vendorsaathi.test' THEN 'nikhil.das@vendorsaathi.test'
    WHEN 'customer.multiaddress@vendorsaathi.test' THEN 'ritika.menon@vendorsaathi.test'
    WHEN 'vendor.online@vendorsaathi.test' THEN 'lakshmi.gowda@vendorsaathi.test'
    WHEN 'vendor.offline@vendorsaathi.test' THEN 'manoj.shetty@vendorsaathi.test'
    WHEN 'vendor.delivery@vendorsaathi.test' THEN 'farah.begum@vendorsaathi.test'
    WHEN 'vendor.pickup@vendorsaathi.test' THEN 'harish.reddy@vendorsaathi.test'
    WHEN 'vendor.both@vendorsaathi.test' THEN 'sunita.desai@vendorsaathi.test'
    WHEN 'vendor.lowstock@vendorsaathi.test' THEN 'prakash.jain@vendorsaathi.test'
    WHEN 'vendor.unavailable@vendorsaathi.test' THEN 'kiran.more@vendorsaathi.test'
    WHEN 'vendor.orders@vendorsaathi.test' THEN 'imran.qureshi@vendorsaathi.test'
    WHEN 'agent.pending@vendorsaathi.test' THEN 'suresh.naik@vendorsaathi.test'
    WHEN 'agent.available@vendorsaathi.test' THEN 'neha.patil@vendorsaathi.test'
    WHEN 'agent.unavailable@vendorsaathi.test' THEN 'arjun.bhat@vendorsaathi.test'
    WHEN 'agent.tasks@vendorsaathi.test' THEN 'deepa.hegde@vendorsaathi.test'
    WHEN 'agent.active@vendorsaathi.test' THEN 'ravi.kumar@vendorsaathi.test'
    WHEN 'agent.completed@vendorsaathi.test' THEN 'salma.shaikh@vendorsaathi.test'
    WHEN 'admin.demo@vendorsaathi.test' THEN 'admin@vendorsaathi.test'
    ELSE provider_email
  END;

-- Step 2: Update users.email
UPDATE users SET email = 
  CASE email
    WHEN 'customer.new@vendorsaathi.test' THEN 'aarav.nair@vendorsaathi.test'
    WHEN 'customer.emptycart@vendorsaathi.test' THEN 'diya.sharma@vendorsaathi.test'
    WHEN 'customer.cart@vendorsaathi.test' THEN 'kabir.singh@vendorsaathi.test'
    WHEN 'customer.active@vendorsaathi.test' THEN 'meera.iyer@vendorsaathi.test'
    WHEN 'customer.completed@vendorsaathi.test' THEN 'rohan.patil@vendorsaathi.test'
    WHEN 'customer.cancelled@vendorsaathi.test' THEN 'sana.khan@vendorsaathi.test'
    WHEN 'customer.pendingpayment@vendorsaathi.test' THEN 'ishaan.verma@vendorsaathi.test'
    WHEN 'customer.paid@vendorsaathi.test' THEN 'ananya.rao@vendorsaathi.test'
    WHEN 'customer.failedpayment@vendorsaathi.test' THEN 'vivaan.joshi@vendorsaathi.test'
    WHEN 'customer.udhaar@vendorsaathi.test' THEN 'pooja.kulkarni@vendorsaathi.test'
    WHEN 'customer.udhaarzero@vendorsaathi.test' THEN 'nikhil.das@vendorsaathi.test'
    WHEN 'customer.multiaddress@vendorsaathi.test' THEN 'ritika.menon@vendorsaathi.test'
    WHEN 'vendor.online@vendorsaathi.test' THEN 'lakshmi.gowda@vendorsaathi.test'
    WHEN 'vendor.offline@vendorsaathi.test' THEN 'manoj.shetty@vendorsaathi.test'
    WHEN 'vendor.delivery@vendorsaathi.test' THEN 'farah.begum@vendorsaathi.test'
    WHEN 'vendor.pickup@vendorsaathi.test' THEN 'harish.reddy@vendorsaathi.test'
    WHEN 'vendor.both@vendorsaathi.test' THEN 'sunita.desai@vendorsaathi.test'
    WHEN 'vendor.lowstock@vendorsaathi.test' THEN 'prakash.jain@vendorsaathi.test'
    WHEN 'vendor.unavailable@vendorsaathi.test' THEN 'kiran.more@vendorsaathi.test'
    WHEN 'vendor.orders@vendorsaathi.test' THEN 'imran.qureshi@vendorsaathi.test'
    WHEN 'agent.pending@vendorsaathi.test' THEN 'suresh.naik@vendorsaathi.test'
    WHEN 'agent.available@vendorsaathi.test' THEN 'neha.patil@vendorsaathi.test'
    WHEN 'agent.unavailable@vendorsaathi.test' THEN 'arjun.bhat@vendorsaathi.test'
    WHEN 'agent.tasks@vendorsaathi.test' THEN 'deepa.hegde@vendorsaathi.test'
    WHEN 'agent.active@vendorsaathi.test' THEN 'ravi.kumar@vendorsaathi.test'
    WHEN 'agent.completed@vendorsaathi.test' THEN 'salma.shaikh@vendorsaathi.test'
    WHEN 'admin.demo@vendorsaathi.test' THEN 'admin@vendorsaathi.test'
    ELSE email
  END;

-- Verification
SELECT '=== UPDATED CUSTOMERS ===' AS section;
SELECT id, email, name FROM users WHERE email LIKE 'customer%' ORDER BY email;

SELECT '=== UPDATED VENDORS ===' AS section;
SELECT id, email, name FROM users WHERE email LIKE 'vendor%' ORDER BY email;

SELECT '=== UPDATED AGENTS ===' AS section;
SELECT id, email, name FROM users WHERE email LIKE 'agent%' ORDER BY email;

SELECT '=== UPDATED ADMIN ===' AS section;
SELECT id, email, name FROM users WHERE email = 'admin@vendorsaathi.test';

SELECT '=== TOTAL UPDATED ===' AS section;
SELECT COUNT(*) AS total FROM users WHERE email LIKE '%vendorsaathi%';

SELECT '=== CONFLICT CHECK ===' AS section;
SELECT COUNT(*) AS duplicate_emails FROM (
  SELECT email, COUNT(*) AS cnt FROM users GROUP BY email HAVING cnt > 1
) sub;