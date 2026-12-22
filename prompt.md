# VendorSaathi — Complete Demo Environment, Accounts, Realistic Data & Application Verification

## 1. Objective

Create a complete, realistic and fully interconnected demonstration environment for VendorSaathi.

The purpose is to allow me to demonstrate the entire application using ready-made login credentials and realistic data across:

1. Customer Android App (Flutter).
2. Vendor + Delivery Agent Android App (Flutter, role-based interfaces).
3. Admin Dashboard (React + Vite + TypeScript).
4. Go Backend API.
5. Supabase PostgreSQL Database.
6. Supabase Storage.

This must be a complete demonstration environment, not merely a collection of test accounts.

Every account must contain the data necessary to demonstrate its supported features. Every store must contain multiple products, and every order, payment, delivery, review and transaction must be connected to the appropriate records.

The Admin Dashboard must display the same actual database data used by both Android applications.

**The existing PRD, database schema, migrations and implemented application code are the source of truth.**

Do not introduce unsupported features or modify existing business logic to accommodate demonstration data.

---

# Phase 1 — Inspect the Existing Project

Before making changes, inspect the complete project.

Examine:

- Project directory structure.
- PRD and project documentation.
- Go backend architecture.
- Database models and migrations.
- Supabase configuration.
- Authentication and authorization.
- Customer application features.
- Vendor/Delivery Agent application features.
- Admin Dashboard features.
- Existing seed scripts.
- Product image directory.
- Supabase Storage buckets and policies.
- Existing database records.

Identify all implemented features that require demonstration data.

Create a feature-to-data mapping that explains which database records are required to demonstrate each feature.

Inspect existing accounts and records to avoid duplicate creation or accidental modification.

### Important restrictions

- Do not invent database tables or columns.
- Do not invent API endpoints.
- Do not bypass application business rules.
- Do not replace existing implementations with mock implementations.
- Do not hardcode dashboard statistics.
- Do not delete existing records.
- Do not modify unrelated application features.
- Do not alter the architecture.

Before implementation, produce a short inspection report and implementation plan.

---

# Phase 2 — Database Safety and Environment Isolation

The existing project uses Supabase PostgreSQL.

Before writing any demonstration data:

1. Identify the exact database configured in the environment.
2. Determine whether it is a dedicated demo/development database or a database containing genuine application data.
3. Inspect existing records.
4. Determine whether existing demo accounts or seed records are already present.
5. Identify the safest existing seeding mechanism.

### Mandatory safety requirements

- Never truncate or reset existing database tables.
- Never delete genuine customer, vendor, agent or transaction records.
- Never overwrite existing accounts.
- Never modify Supabase credentials.
- Never expose database credentials in generated reports.
- Never seed demonstration accounts into a database containing genuine user data without explicit authorization.
- Never weaken authentication or authorization to make demonstration accounts work.

If the database cannot be safely identified as a demo environment, stop before inserting data and report what needs confirmation.

Use a dedicated demo-data marker or deterministic identifiers to distinguish seeded records.

The seeding mechanism must be repeatable and idempotent.

---

# Phase 3 — Demonstration Account Creation

Create realistic fictional Indian demonstration identities.

Use fictional names, email addresses, phone numbers and personal details. Do not use real individuals' private information.

## Shared Password

Use exactly the same password for every demonstration account:

`Demo@12345`

This includes:

- All customer accounts.
- All vendor accounts.
- All delivery agent accounts.
- The administrator demonstration account.

Requirements:

- Use the existing secure password hashing mechanism.
- Never store plaintext passwords in the database.
- Ensure accounts can authenticate through the actual applications.
- Preserve existing role-based authorization.
- Do not weaken password validation or security requirements.
- Keep these shared credentials restricted to the demo environment.

---

## 3A. Customer Accounts

Create at least 8 customer accounts.

Use realistic fictional Indian names and valid-looking Indian contact details.

Each customer must contain all fields supported by the existing customer model, including:

- Full name.
- Email.
- Phone number.
- Password hash.
- Account status.
- Registration date.
- Saved address.
- Street and locality.
- City.
- State.
- PIN code.
- Address coordinates, if supported.
- Order history.
- Cart information, where supported.
- Payment history.
- Reviews and ratings.
- Notifications.
- Udhaar information, where supported.

### Required customer scenarios

Distribute the accounts across these scenarios:

1. New customer with no orders.
2. Customer with completed orders.
3. Customer with active orders.
4. Customer with cancelled orders.
5. Customer who has used delivery.
6. Customer who has used pickup.
7. Customer who has used Udhaar.
8. Customer with multiple purchases and reviews.

Ensure that every account has internally consistent information.

Respect the actual saved-address and cart restrictions implemented in the application.

---

## 3B. Vendor Accounts and Stores

Create at least 6 vendor accounts.

Each vendor should represent a separate realistic fictional Indian store.

Use believable local store names rather than famous brands or existing business identities.

Each vendor must contain:

- Owner's full name.
- Email.
- Phone number.
- Secure password hash.
- Store name.
- Store description.
- Store category.
- Complete store address.
- Locality.
- City.
- State.
- PIN code.
- Store coordinates.
- Opening hours.
- Store availability.
- Delivery settings.
- Pickup settings.
- Approval status.
- Registration date.
- Product catalogue.
- Inventory information.
- Order history.
- Sales data.
- Earnings.
- Commission information.
- Customer reviews.
- Notifications.

Use realistic fictional locations in the project-supported service area. Do not invent geographical coordinates unrelated to the stated address.

### Store category examples

Use a suitable combination of:

- Grocery and provisions.
- Fruits and vegetables.
- Bakery.
- Dairy products.
- Stationery.
- Mobile accessories.

### Required vendor scenarios

1. Approved and online.
2. Approved but offline.
3. Approved with low inventory.
4. Approved with substantial order history.
5. Pending admin approval.
6. Rejected or suspended, if supported by the actual application.

Respect the rule that offline vendors cannot accept new orders.

Do not artificially change approval status or bypass approval restrictions.

---

## 3C. Product Catalogues — Strict Image Availability Rule

This is one of the most important requirements.

**Only create products for which a suitable, actual product image already exists inside the existing `product_images/` directory.**

Do not create products first and search for images afterwards.

### Step 1: Inventory Existing Images

Recursively inspect the entire existing `product_images/` directory.

Identify:

- Actual filename.
- File extension.
- Image format.
- Dimensions.
- Transparency, if applicable.
- Visual content.
- Product represented.
- Whether the image is suitable for use in the application.

Inspect the images visually when filenames alone are insufficient to identify their contents.

Do not assume that every image in the directory represents a product. Exclude:

- Logos.
- Banners.
- Illustrations.
- Screenshots.
- Icons.
- Unrelated graphics.
- Duplicate images where they do not represent distinct products.

### Step 2: Build an Image-to-Product Mapping

Before inserting products, create a mapping containing:

| Product Name | Category | Existing Image Filename | Image Path |
|---|---|---|---|

Every proposed product must have a verified matching image.

### Step 3: Create Products

After completing the image inventory, distribute the available matching products among the six vendor stores.

Target 10–15 products per store only when enough suitable images exist.

If fewer images are available, create fewer products.

**The number of available matching images determines the product count. Never invent products to meet a target.**

Use real products commonly available in the Indian market.

Examples include:

**Grocery**
- Basmati rice.
- Toor dal.
- Sugar.
- Wheat flour.
- Sunflower oil.
- Salt.
- Tea powder.
- Coffee powder.

**Fruits and vegetables**
- Tomato.
- Onion.
- Potato.
- Banana.
- Apple.
- Orange.
- Carrot.
- Beans.

**Bakery**
- Bread.
- Bun.
- Chocolate cake.
- Cookies.
- Puffs.
- Rusk.

**Dairy**
- Milk.
- Butter.
- Paneer.
- Cheese.
- Curd.

**Stationery**
- Notebook.
- Ball pen.
- Pencil.
- Eraser.
- A4 paper.
- Geometry box.

**Mobile accessories**
- USB-C cable.
- Charger.
- Earphones.
- Power bank.
- Screen protector.
- Phone case.

These are examples only. Seed a product only when its matching image exists.

### Step 4: Product Data

For each seeded product, populate every field supported by the existing schema:

- Product name.
- Description.
- Category.
- Price in INR.
- Discount price, where supported.
- Unit or quantity.
- Product image reference.
- Inventory quantity.
- Availability.
- Vendor association.
- Product variants, where supported.
- Creation timestamp.
- Updated timestamp.

Use plausible Indian retail prices.

Allow the same product to have different prices across different stores where appropriate.

Ensure different stores have their own catalogues and inventory.

### Strict Prohibitions

Never:

- Create a product without an image.
- Use placeholder images.
- Use generic icons as product photos.
- Assign unrelated images to products.
- Download product images from external websites.
- Generate new product images.
- Use arbitrary external image URLs.
- Reuse one image across unrelated products.
- Modify or delete original product images.
- Confuse the official brand logos with product images.

If a suitable image does not exist, exclude that product.

### Product Image Acceptance Criteria

Every seeded product must:

1. Have a verified matching source image in `product_images/`.
2. Have a valid reference to the appropriate Supabase Storage object or existing storage mechanism.
3. Load successfully in the Customer App.
4. Load successfully in the Vendor App wherever the product is displayed.
5. Load successfully in the Admin Dashboard wherever the product is displayed.

There must be zero seeded products with missing, broken or unrelated images.

---

## 3D. Delivery Agent Accounts

Create at least 5 delivery agent accounts.

Use realistic fictional Indian names.

Each agent should contain:

- Full name.
- Email.
- Phone number.
- Secure password hash.
- Agent profile.
- Driving licence information.
- Vehicle information, where supported.
- Approval status.
- Availability status.
- Assigned deliveries.
- Completed deliveries.
- Delivery earnings.
- Notifications.
- Registration date.

Use clearly fictional demonstration licence identifiers.

Do not use real driving licence numbers or actual personal documents.

### Required agent scenarios

1. Approved and available.
2. Approved but unavailable.
3. Approved with an active delivery.
4. Approved with completed deliveries.
5. Pending admin approval.

Ensure the Vendor + Delivery Agent app displays the correct interface and permissions for each role.

---

## 3E. Administrator Account

Create at least one administrator demonstration account if supported by the existing authentication and role system.

Use:

- A realistic fictional administrator identity.
- A dedicated email address.
- The shared password `Demo@12345`.
- The existing administrator role.
- The normal secure authentication process.

Do not grant administrator permissions to any customer, vendor or delivery agent.

Do not bypass RBAC.

---

# Phase 4 — Interconnected Demonstration Transactions

Create at least 30–40 realistic orders, depending on the available products, accounts and supported business rules.

Every order must reference actual seeded:

- Customer.
- Vendor.
- Products.
- Order items.
- Payment records.
- Delivery records, where applicable.

Do not create disconnected or fabricated transaction records.

### Required order scenarios

Include suitable examples of:

1. Newly placed order.
2. Vendor confirmation pending.
3. Accepted order.
4. Preparing order.
5. Ready for pickup.
6. Delivery requested.
7. Agent assigned.
8. Delivery in progress.
9. Successfully delivered.
10. Customer cancellation.
11. Vendor cancellation.
12. Pickup order.
13. Udhaar order.
14. Cash payment order.
15. Razorpay Test Mode order.
16. Failed or expired order, if supported.

Follow the actual order state machine.

Do not create impossible order and payment status combinations.

### Order Data

Populate all supported fields, including:

- Order ID.
- Customer.
- Vendor.
- Product references.
- Item quantities.
- Item prices.
- Subtotal.
- Discounts.
- Delivery fee.
- Total amount.
- Payment method.
- Payment status.
- Order status.
- Order creation time.
- Relevant status timestamps.
- Customer address snapshot.
- Vendor information snapshot.
- Delivery assignment.
- Other required transaction metadata.

### Business Rules

- One vendor per order.
- Correct inventory handling.
- Correct price calculations.
- Correct delivery fees.
- Pickup orders must have zero delivery fee.
- Do not add GST.
- Preserve existing order lifecycle transitions.
- Do not fabricate payment gateway success responses.

All calculations must be mathematically consistent.

---

# Phase 5 — Demonstrate Other Implemented Features

Inspect the actual application and create the required data for all supported features.

Do not create database records for features that do not exist.

## 5A. Payments

Include examples of:

- Razorpay Test Mode transactions.
- Cash payments.
- Udhaar transactions.
- Successful payments.
- Failed payments, where supported.
- Refund requests and refunds, where supported.

Use the existing payment implementation.

Do not insert arbitrary production payment identifiers or falsely claim real Razorpay payments occurred.

## 5B. Delivery

Create interconnected delivery records demonstrating:

- Delivery assignment.
- Agent acceptance.
- Pickup.
- In-progress delivery.
- Successful delivery.
- Delivery fee calculation.
- Agent earnings.
- Delivery status updates.

Respect the existing OpenStreetMap and OSRM implementation.

Use geographically sensible coordinates.

Do not fabricate GPS history if the existing system stores only the latest active delivery location.

Respect the rule that GPS tracking is used only during active deliveries.

## 5C. Reviews and Ratings

Create realistic fictional customer reviews.

Include:

- Customer reference.
- Product/store reference.
- Rating.
- Review text.
- Timestamp.

Ensure the reviews satisfy existing purchase and review eligibility rules.

## 5D. Udhaar

Where implemented, create:

- Customer credit records.
- Outstanding balances.
- Repayment history.
- Partial repayments.
- Fully repaid examples.
- Pending repayment examples.

Ensure balances reconcile exactly with transaction history.

## 5E. Notifications

Create realistic notifications for:

- New orders.
- Order confirmation.
- Order preparation.
- Delivery assignment.
- Delivery updates.
- Payment updates.
- Vendor approval.
- Agent approval.
- Other supported application events.

## 5F. AI Assistant

If the existing application supports stored assistant conversations, create suitable demonstration scenarios such as:

- Finding nearby grocery products.
- Finding a store.
- Checking product availability.
- Asking about an existing order.
- Asking about delivery status.

Do not bypass assistant authorization, safety or actual AI integration.

Do not insert fake responses into real production conversation history.

## 5G. Accessibility and Localization

Where supported, ensure demonstration data allows the following to be shown:

- English.
- Kannada.
- Hindi.
- Tap-to-Read functionality.

Do not alter the existing translation or TTS implementation.

---

# Phase 6 — Admin Dashboard Data Synchronization

The Admin Dashboard must use the same seeded database records as the two Android applications.

Do not create separate frontend-only demo records.

Ensure that all existing administrative features display the seeded data correctly.

The administrator must be able to demonstrate:

1. Dashboard overview.
2. Customer management.
3. Vendor management.
4. Vendor approval and rejection.
5. Delivery agent management.
6. Agent approval and rejection.
7. Product catalogue.
8. Inventory.
9. Order management.
10. Payment management.
11. Udhaar management.
12. Refund management, if implemented.
13. Commission configuration.
14. Delivery pricing configuration.
15. Sales analytics.
16. Revenue analytics.
17. Delivery earnings.
18. Product performance.
19. Order trends.
20. Notifications.
21. Other implemented administrative features.

### Analytics Requirements

Ensure the dashboard calculates its data from actual seeded database records.

It must display meaningful:

- Total customers.
- Total vendors.
- Approved vendors.
- Pending vendor approvals.
- Total agents.
- Pending agent approvals.
- Total products.
- Total orders.
- Completed orders.
- Cancelled orders.
- Total sales.
- Revenue.
- Delivery fees.
- Agent earnings.
- Payment breakdown.
- Product performance.
- Order trends.

Ensure there are no hardcoded dashboard statistics or fabricated chart values.

Verify that counts and totals reconcile with the database.

---

# Phase 7 — Product Images and Supabase Storage

Inspect the existing `product_images/` directory and current Supabase Storage configuration.

Use the existing product images only.

### Requirements

1. Preserve original image files.
2. Identify the correct image for each product.
3. Upload images to the correct existing Supabase Storage bucket, if required.
4. Avoid duplicate uploads.
5. Follow existing storage access and URL conventions.
6. Ensure images are accessible to the appropriate application users.
7. Ensure product images load in the Flutter apps and Admin Dashboard.
8. Do not change the official branding assets.
9. Do not replace or mix `weblogo`, `custlogo` and `vendlogo` with product images.

If an image cannot be uploaded or accessed, exclude its associated product and report the issue.

Do not silently substitute another image.

---

# Phase 8 — Seeding Implementation

Use the existing seed scripts and backend architecture wherever possible.

Create or update a dedicated demo seeding mechanism.

### Requirements

- Idempotent.
- Repeatable.
- Relationally consistent.
- Deterministic demo identifiers.
- Safe against duplicate accounts.
- Compatible with existing migrations.
- Compatible with existing authentication.
- Compatible with Supabase.
- Safe for the demo environment.

Seed records in the correct dependency order:

1. Administrator.
2. Customers.
3. Vendors.
4. Stores.
5. Delivery agents.
6. Products and inventory.
7. Customer addresses.
8. Orders and order items.
9. Payments.
10. Deliveries.
11. Earnings and commissions.
12. Reviews.
13. Udhaar transactions.
14. Notifications.
15. Assistant conversations, if supported.

Respect foreign keys, constraints, triggers and database transactions.

Never disable constraints just to make seeding easier.

Never overwrite unrelated existing records.

---

# Phase 9 — Actual Application Verification

Do not consider database insertion sufficient verification.

Test the actual applications and backend.

## 9A. Authentication Verification

Test login using the shared password for:

- Customer accounts.
- Vendor accounts.
- Delivery agent accounts.
- Administrator account.

Verify:

- Correct credentials.
- Correct role.
- Correct permissions.
- Correct application navigation.
- Correct protected endpoint access.
- Appropriate approval restrictions.

Test that customers cannot access vendor or admin functionality and that vendors and agents cannot access administrator functionality.

## 9B. Customer App

Verify:

- Login.
- Home screen.
- Vendor discovery.
- Product catalogue.
- Product details.
- Product images.
- Cart.
- Checkout.
- Delivery and pickup.
- Payment selection.
- Order history.
- Order details.
- Delivery tracking.
- Reviews.
- Udhaar.
- Profile.
- Notifications.
- Localization.
- Tap-to-Read.

Only test features that are actually implemented.

## 9C. Vendor + Delivery Agent App

Verify:

- Vendor login.
- Agent login.
- Role-specific interfaces.
- Vendor dashboard.
- Product catalogue.
- Inventory.
- New orders.
- Order acceptance.
- Order preparation.
- Pickup readiness.
- Delivery request.
- Agent assignment.
- Agent delivery workflow.
- Earnings.
- Notifications.
- Availability controls.

## 9D. Admin Dashboard

Verify:

- Admin login.
- Dashboard overview.
- Customer records.
- Vendor records.
- Agent records.
- Approval workflows.
- Product catalogue.
- Orders.
- Payments.
- Refunds, where implemented.
- Udhaar.
- Commission configuration.
- Delivery pricing.
- Analytics.
- Reports.

## 9E. Image Verification

Verify every seeded product image.

Check that:

- The correct image appears with the correct product.
- Images load successfully.
- No broken image references exist.
- No unrelated images appear.
- Images are available across the relevant applications.

## 9F. Automated Tests

Run the appropriate existing checks:

- Backend Go tests.
- Backend build.
- Customer Flutter tests.
- Customer Flutter analysis.
- Vendor Flutter tests.
- Vendor Flutter analysis.
- Admin Dashboard tests.
- Admin Dashboard production build.

Do not modify unrelated tests simply to make the test suite pass.

Report pre-existing failures separately from newly introduced failures.

---

# Phase 10 — Final Demonstration Credentials and Audit Report

Create:

`audit_reports/demo_accounts_and_seed_report.md`

The report must contain the following.

## 10A. Login Credentials

List every account created.

Use this table format:

| Application | Role | Person | Email | Password | Status |
|---|---|---|---|---|---|
| Customer App | Customer | ... | ... | Demo@12345 | Active |
| Vendor App | Vendor | ... | ... | Demo@12345 | Approved |
| Vendor App | Delivery Agent | ... | ... | Demo@12345 | Approved |
| Admin Dashboard | Administrator | ... | ... | Demo@12345 | Active |

Include all created accounts and exact login email addresses.

## 10B. Store Information

For every store, list:

- Store name.
- Owner.
- Category.
- Address.
- PIN code.
- Approval status.
- Availability.
- Product count.

## 10C. Product Catalogue

For every store, list:

- Product name.
- Category.
- Price.
- Stock.
- Availability.
- Actual image filename.

## 10D. Image Audit

Include:

| Product | Store | Original Image Filename | Storage Reference | Loading Verification |
|---|---|---|---|---|

Also report:

- Total images discovered.
- Total suitable product images.
- Total products seeded.
- Unmatched images.
- Products excluded due to missing images.
- Upload failures.
- Image-loading failures.

The report must confirm that zero products were seeded without a matching image.

## 10E. Demonstration Workflow Guide

Create practical demonstration scenarios with the exact account credentials and record IDs required.

Examples:

**Workflow 1 — Complete Customer Purchase**
1. Log in as a customer.
2. Browse a store.
3. Select a product.
4. Add it to the cart.
5. Complete checkout.
6. Select a payment method.
7. Place the order.
8. Verify the order in the Vendor app and Admin Dashboard.

**Workflow 2 — Vendor Order Processing**
1. Log in as an approved vendor.
2. Open the incoming order.
3. Accept the order.
4. Update preparation status.
5. Mark the order ready.
6. Verify the updated status in the Customer App.

**Workflow 3 — Delivery Agent**
1. Log in as an approved delivery agent.
2. View available delivery requests.
3. Accept an assigned delivery.
4. Update delivery progress.
5. Complete delivery.
6. Verify delivery status and earnings.

**Workflow 4 — Admin Management**
1. Log in as administrator.
2. View dashboard analytics.
3. Review pending vendor applications.
4. Review pending agent applications.
5. Inspect orders and payments.
6. Review product and sales analytics.

Also create workflows for pickup, cash, Razorpay Test Mode, Udhaar, cancellation and reviews wherever supported.

Use actual account emails and actual seeded order IDs.

## 10F. Database Summary

Report actual record counts:

- Customers.
- Vendors.
- Stores.
- Delivery agents.
- Administrators.
- Products.
- Inventory records.
- Orders.
- Order items.
- Payments.
- Deliveries.
- Reviews.
- Udhaar transactions.
- Notifications.
- Other seeded records.

## 10G. Test Results

Provide:

- Login verification.
- RBAC verification.
- Backend test results.
- Customer Flutter test results.
- Vendor Flutter test results.
- Admin Dashboard test results.
- Product image verification.
- End-to-end workflow verification.
- Known failures.
- Unsupported scenarios.

## 10H. Changed Files

List every created and modified file, with a short explanation.

---

# Final Mandatory Instructions

1. The existing PRD and actual implementation are the source of truth.
2. Create realistic fictional Indian demonstration identities.
3. Use real Indian market products and plausible INR prices.
4. Every demonstration account must use `Demo@12345`.
5. Every store must have multiple products where matching images are available.
6. **Only seed products with verified, matching images already present in `product_images/`.**
7. Do not generate, download or invent product images.
8. Do not create products without images.
9. Ensure all orders and transactions reference valid seeded accounts and products.
10. Ensure the Admin Dashboard displays the same database data as both Android applications.
11. Never hardcode dashboard metrics.
12. Never bypass authentication, authorization, approval or business rules.
13. Do not introduce unsupported functionality.
14. Do not delete or overwrite genuine existing data.
15. Do not change unrelated UI or application functionality.
16. Do not expose secrets in source files or reports.
17. Do not declare success until actual login and major workflows have been tested.

## Execution Instructions

Follow this order:

**Step 1:** Inspect the complete project and report the implementation plan.

**Step 2:** Inventory `product_images/` and prepare the verified image-to-product mapping.

**Step 3:** Verify that the configured database is safe for demonstration data. Stop if confirmation is needed.

**Step 4:** Implement the idempotent demo seeding mechanism.

**Step 5:** Seed the demonstration accounts and interconnected data.

**Step 6:** Upload and verify the matching product images using the existing storage architecture.

**Step 7:** Verify authentication, role permissions and application workflows.

**Step 8:** Verify Admin Dashboard synchronization and analytics.

**Step 9:** Run tests and create the final audit report.

Do not skip phases or claim completion based only on successful database inserts.

**The final result must be a ready-to-use VendorSaathi demonstration environment with working login credentials, realistic connected data, verified product images and a synchronized Admin Dashboard.**