import {
  BarChart3,
  Bike,
  BookOpen,
  ClipboardCheck,
  ClipboardList,
  Compass,
  LayoutDashboard,
  LocateFixed,
  MapPinned,
  Navigation,
  PackageCheck,
  ScanLine,
  Search,
  ShieldCheck,
  ShoppingBag,
  ShoppingBasket,
  Star,
  Store,
  Truck,
  Users,
  Wallet,
  MapPin,
  RotateCcw,
  MessageSquare,
  Key,
  Award,
  Home,
  IndianRupee,
  TrendingUp,
  ListChecks,
  Archive,
  BookOpen as BookOpenIcon,
  UserCheck,
  Settings,
  CreditCard as CreditCardIcon,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';

export interface NavLink {
  label: string;
  href: string;
  sectionId: string;
}

export const NAV_LINKS: NavLink[] = [
  { label: 'Home', href: '#home', sectionId: 'home' },
  { label: 'How It Works', href: '#how-it-works', sectionId: 'how-it-works' },
  { label: 'Customer App', href: '#customers', sectionId: 'customers' },
  { label: 'Vendor App', href: '#vendors', sectionId: 'vendors' },
  { label: 'Delivery', href: '#delivery', sectionId: 'delivery' },
  { label: 'Download', href: '#download', sectionId: 'download' },
  { label: 'About', href: '#about', sectionId: 'about' },
  { label: 'Contact', href: '#contact', sectionId: 'contact' },
];

export const SECTION_IDS = [
  'home',
  'how-it-works',
  'customers',
  'vendors',
  'delivery',
  'download',
  'admin',
  'about',
  'contact',
];

export interface ContentItem {
  title: string;
  description: string;
  icon: LucideIcon;
}

export const STEPS: ContentItem[] = [
  {
    title: 'Customers discover & order',
    description:
      'Open the Customer App to see nearby vendors on an interactive map and a distance-sorted list. Browse products, add to a single-vendor cart, and choose cash, UPI, or online payment.',
    icon: MapPinned,
  },
  {
    title: 'Vendors receive & prepare',
    description:
      'Vendors get new orders in a clear queue with status timeline. Accept, prepare, and mark orders ready for pickup or dispatch for delivery — all from the Vendor App.',
    icon: ClipboardList,
  },
  {
    title: 'Delivery partners fulfil',
    description:
      'Assigned delivery agents see pickup and drop-off details, navigate with GPS sharing, and update status from pickup through to delivered. Customers track live on the map.',
    icon: Bike,
  },
  {
    title: 'Order completed',
    description:
      'Customers receive their order, can rate the experience, earn loyalty points, and reorder easily. Vendors see sales analytics and udhaar settlements.',
    icon: PackageCheck,
  },
];

export const FEATURES: ContentItem[] = [
  {
    title: 'Nearby vendor discovery',
    description:
      'Find local stores around you with an interactive map and a list sorted by distance.',
    icon: MapPinned,
  },
  {
    title: 'Product browsing',
    description:
      'Explore each vendor\'s catalogue with prices, availability, and Kannada product names.',
    icon: Store,
  },
  {
    title: 'Cart & checkout',
    description:
      'Build a single-vendor cart, apply loyalty rewards, and choose cash, UPI, or gateway payment.',
    icon: ShoppingBasket,
  },
  {
    title: 'Order management',
    description:
      'Follow every order through placed, accepted, preparing, ready, and picked up/delivered.',
    icon: ClipboardList,
  },
  {
    title: 'Live delivery tracking',
    description:
      'See your delivery partner\'s shared GPS location and the road route on the map.',
    icon: Navigation,
  },
  {
    title: 'Digital payments',
    description:
      'Choose cash, UPI, or gateway payments, with payment status recorded against the order.',
    icon: CreditCardIcon,
  },
  {
    title: 'Customer reviews',
    description:
      'Rate completed orders and share honest feedback to help neighbours shop well.',
    icon: Star,
  },
  {
    title: 'Vendor management',
    description:
      'Run your storefront, catalogue, inventory, order queue, and udhaar ledger in one app.',
    icon: LayoutDashboard,
  },
];

// Customer App Features - based on actual implementation
export const CUSTOMER_FEATURES: ContentItem[] = [
  {
    title: 'Discover nearby vendors',
    description:
      'Interactive map and distance-sorted list show open shops around you with real-time availability.',
    icon: MapPin,
  },
  {
    title: 'Browse products & categories',
    description:
      'View vendor catalogues with images, prices, stock status, and bilingual names (English & Kannada).',
    icon: Search,
  },
  {
    title: 'Smart single-vendor cart',
    description:
      'Add items from one vendor at a time. Automatic cart replacement prompt when switching vendors.',
    icon: ShoppingBasket,
  },
  {
    title: 'Flexible checkout & payments',
    description:
      'Saved addresses, loyalty points redemption, and multiple payment options — cash, UPI, or online.',
    icon: CreditCardIcon,
  },
  {
    title: 'Live order tracking',
    description:
      'Follow order status from placed → accepted → preparing → ready → out for delivery → delivered with GPS map.',
    icon: Navigation,
  },
  {
    title: 'Order history & reorder',
    description:
      'View past orders with full details, request cancellations, and quickly reorder previous purchases.',
    icon: RotateCcw,
  },
  {
    title: 'Loyalty rewards program',
    description:
      'Earn points on every completed order (1 point per ₹10 spent). Redeem points as discounts at checkout. Tiered membership: Bronze, Silver, Gold.',
    icon: Award,
  },
  {
    title: 'Saved addresses',
    description:
      'Store multiple delivery addresses with default selection for faster checkout.',
    icon: Home,
  },
  {
    title: 'Bilingual support',
    description:
      'Full English and Kannada (ಕನ್ನಡ) language support across all screens and notifications.',
    icon: MessageSquare,
  },
  {
    title: 'Voice Assistant',
    description:
      'AI-powered voice interface for hands-free product search, ordering, and order status queries.',
    icon: Key,
  },
];

// Vendor App Features - based on actual implementation
export const VENDOR_FEATURES: ContentItem[] = [
  {
    title: 'Dashboard & analytics',
    description:
      'Real-time sales summary, revenue trends (7-day chart), order counts, average order value, demand forecasting, and weather insights.',
    icon: TrendingUp,
  },
  {
    title: 'Order management queue',
    description:
      'Unified order view with status timeline: Pending → Accepted → Preparing → Ready → Out for Delivery/Delivered. One-tap status updates.',
    icon: ListChecks,
  },
  {
    title: 'Product catalogue management',
    description:
      'Add, edit, and organize products with categories, prices, stock levels, images, and bilingual descriptions. Bulk availability toggles.',
    icon: BookOpenIcon,
  },
  {
    title: 'Inventory tracking',
    description:
      'Per-product stock quantities with low-stock alerts. Real-time sync with order fulfilment to prevent overselling.',
    icon: Archive,
  },
  {
    title: 'Payments & settlements',
    description:
      'Track completed order payments, gateway settlements, cash collections, and payout summaries with date-range filters.',
    icon: IndianRupee,
  },
  {
    title: 'Udhaar (credit) ledger',
    description:
      'Customer-wise credit accounts with running balances, repayment recording, and transaction history — digitising the traditional paper bahi-khata.',
    icon: Wallet,
  },
  {
    title: 'Store availability & GPS',
    description:
      'Toggle store open/closed status. Broadcast GPS location for accurate distance calculation on customer map.',
    icon: MapPin,
  },
  {
    title: 'Delivery Agent mode',
    description:
      'Built-in delivery partner interface: assigned deliveries with pickup/drop-off details, status flow (Assigned → Picked Up → On the Way → Delivered), live GPS sharing, customer calling, and earnings history.',
    icon: Truck,
  },
  {
    title: 'Bilingual & voice support',
    description:
      'Full English and Kannada support. Voice Assistant for hands-free order management and analytics queries.',
    icon: MessageSquare,
  },
];

// Delivery Agent Features
export const DELIVERY_FEATURES: ContentItem[] = [
  {
    title: 'Assigned deliveries',
    description:
      'View all active delivery assignments with clear pickup (vendor) and drop-off (customer) details, order value, and distance.',
    icon: PackageCheck,
  },
  {
    title: 'Pickup to drop-off flow',
    description:
      'Simple status progression: Assigned → Picked Up → On the Way → Delivered. One-tap updates with automatic customer notifications.',
    icon: Truck,
  },
  {
    title: 'Live GPS sharing',
    description:
      'Broadcast real-time location so customers can track the delivery on the map. Automatic start/stop with status changes.',
    icon: Navigation,
  },
  {
    title: 'Customer coordination',
    description:
      'Direct call button to contact the customer from the delivery screen for address clarification or handover.',
    icon: UserCheck,
  },
  {
    title: 'Earnings & history',
    description:
      'Track completed deliveries, earnings per order, and total payouts. Filterable history with date ranges and status.',
    icon: IndianRupee,
  },
  {
    title: 'Availability toggle',
    description:
      'Go online/offline to control assignment eligibility. Profile screen with agent details and performance metrics.',
    icon: Settings,
  },
];

export const CUSTOMER_HIGHLIGHTS: ContentItem[] = [
  {
    title: 'Discover nearby shops',
    description:
      'A live map and a nearby list make it easy to see who is open around you.',
    icon: Compass,
  },
  {
    title: 'Browse real catalogues',
    description:
      'Products, prices, and availability from the vendor — in English or Kannada.',
    icon: Search,
  },
  {
    title: 'Place orders',
    description:
      'A focused single-vendor cart with rewards and flexible payment options.',
    icon: ShoppingBag,
  },
  {
    title: 'Track deliveries',
    description:
      'Watch order milestones and your delivery partner\'s location in real time.',
    icon: LocateFixed,
  },
  {
    title: 'Manage your orders',
    description:
      'Revisit past orders, saved addresses, loyalty points, and reviews.',
    icon: ClipboardCheck,
  },
];

export const VENDOR_BENEFITS: ContentItem[] = [
  {
    title: 'A storefront that stays open',
    description:
      'Publish your shop details and availability so nearby customers can find you.',
    icon: Store,
  },
  {
    title: 'Catalogue & inventory',
    description:
      'Add products, update prices and stock, and keep your catalogue current.',
    icon: BookOpen,
  },
  {
    title: 'Orders in one queue',
    description:
      'Accept, prepare, and update orders with a clear, shared status timeline.',
    icon: ClipboardList,
  },
  {
    title: 'Sales insights',
    description:
      'Review revenue, completed orders, and seven-day sales trends in the vendor portal.',
    icon: BarChart3,
  },
  {
    title: 'Digital customer reach',
    description:
      'Be discoverable to customers who are already shopping in your neighbourhood.',
    icon: Users,
  },
  {
    title: 'Udhaar, digitised',
    description:
      'Keep a customer-wise credit ledger and record repayments without a paper book.',
    icon: Wallet,
  },
];

export const DELIVERY_POINTS: ContentItem[] = [
  {
    title: 'Assigned deliveries',
    description:
      'See active delivery assignments with clear pickup and drop-off details.',
    icon: PackageCheck,
  },
  {
    title: 'Pickup to drop-off flow',
    description:
      'Move each delivery from pickup through to delivered with simple status updates.',
    icon: Truck,
  },
  {
    title: 'Customer coordination',
    description:
      'Call the customer directly from the delivery screen when you need to.',
    icon: Bike,
  },
  {
    title: 'Live location sharing',
    description:
      'Share your GPS location so customers can follow the delivery on the map.',
    icon: Navigation,
  },
];

export const ADMIN_CAPABILITIES: ContentItem[] = [
  {
    title: 'Vendors & customers',
    description: 'Oversee onboarding and account records.',
    icon: Users,
  },
  {
    title: 'Orders & delivery',
    description: 'Monitor operations and delivery agents.',
    icon: ClipboardList,
  },
  {
    title: 'Review moderation',
    description: 'Keep customer feedback helpful and fair.',
    icon: ShieldCheck,
  },
  {
    title: 'Audit logs',
    description: 'Trace administrative actions with a clear record.',
    icon: ScanLine,
  },
];

export const VALUES: ContentItem[] = [
  {
    title: 'Local first',
    description:
      'The shop around the corner should be as easy to reach as the big marketplace.',
    icon: MapPinned,
  },
  {
    title: 'Clear by design',
    description:
      'Simple flows for customers, vendors, and delivery partners — in two languages.',
    icon: Compass,
  },
  {
    title: 'Trust in every order',
    description:
      'Transparent order states, tracked deliveries, and honest customer feedback.',
    icon: ShieldCheck,
  },
];

export const SITE_DESCRIPTION =
  'VendorSaathi is a local commerce platform that connects neighbourhood vendors with nearby customers, with ordering, payments, delivery tracking, a vendor portal, and a delivery agent app — all in one ecosystem.';
