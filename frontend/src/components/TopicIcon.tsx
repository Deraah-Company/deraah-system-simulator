// أيقونات SVG مرسومة بالكود لكل موضوع (بدل الإيموجي) — من النموذج المعتمد.
const ICON_PATHS: Record<string, string> = {
 'open-shift':'<path d="M4 18h16M6 18a6 6 0 0 1 12 0M12 5V3M5.6 7.6 4.2 6.2M18.4 7.6l1.4-1.4"/>',
 'close-shift':'<path d="M20 14.5A8.5 8.5 0 1 1 9.5 4a7 7 0 0 0 10.5 10.5Z"/>',
 'xz':'<path d="M6 3h12v18l-2-1.5L14 21l-2-1.5L10 21l-2-1.5L6 21Z M9 8h6M9 12h6"/>',
 'home-tour':'<path d="M4 11 12 4l8 7M6 9.5V20h12V9.5M10 20v-5h4v5"/>',
 'change-pass':'<circle cx="8" cy="15" r="4.5"/><path d="m11.2 11.8 8-8M17 6l3 3M14.5 8.5l2.5 2.5"/>',
 'mgr-links':'<path d="M10 14a4 4 0 0 0 6 0l3-3a4 4 0 1 0-6-6l-1.5 1.5M14 10a4 4 0 0 0-6 0l-3 3a4 4 0 1 0 6 6l1.5-1.5"/>',
 'hw-station':'<path d="M7 8V4h10v4M5 8h14a2 2 0 0 1 2 2v6h-4M3 16v-6a2 2 0 0 1 2-2M7 14h10v7H7Z"/>',
 'price-check':'<path d="M3.5 12.5v-9h9L21 12l-8.5 8.5Z"/><circle cx="8" cy="8" r="1.6"/>',
 'stock-search':'<path d="M12 3 21 8v8l-9 5-9-5V8Z M3 8l9 5 9-5M12 13v8"/>',
 'invoices':'<path d="M6 3h12v18l-2-1.5L14 21l-2-1.5L10 21l-2-1.5L6 21Z M9 8h6M9 12h6M9 16h4"/>',
 'reports':'<path d="M4 20V10M10 20V4M16 20v-8M22 20H2" transform="translate(-1 0)"/>',
 'transfers':'<path d="M4 8h13M13 4l4 4-4 4M20 16H7M11 12l-4 4 4 4"/>',
 'sale-start':'<path d="M3 4h2l2.4 12.2A2 2 0 0 0 9.4 18h8.9a2 2 0 0 0 2-1.6L21.5 8H6"/><circle cx="10" cy="21" r="1"/><circle cx="18" cy="21" r="1"/>',
 'sale-product':'<path d="M10 3h4M11 3v4l-2 3v10a1.5 1.5 0 0 0 1.5 1.5h3A1.5 1.5 0 0 0 15 20V10l-2-3V3M9 14h6"/>',
 'sale-customer':'<circle cx="12" cy="8" r="4"/><path d="M4.5 20.5a7.5 7.5 0 0 1 15 0"/>',
 'sale-qty':'<path d="M9 4 7 20M17 4l-2 16M4 9h17M3 15h17"/>',
 'sale-coupon':'<path d="M3 9V7a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v2a3 3 0 0 0 0 6v2a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-2a3 3 0 0 0 0-6Z M14 5v2M14 11v2M14 17v2"/>',
 'sale-cash':'<rect x="3" y="7" width="18" height="11" rx="2"/><circle cx="12" cy="12.5" r="3"/><path d="M6.5 10.5h.01M17.5 15h.01"/>',
 'sale-qitaf':'<rect x="7" y="3" width="10" height="18" rx="2.5"/><path d="M11 18h2"/>',
 'sale-tamara':'<rect x="3" y="6" width="18" height="13" rx="2.5"/><path d="M3 10.5h18M7 15.5h4"/>',
 'sale-hold':'<circle cx="12" cy="12" r="9"/><path d="M10 8.5v7M14 8.5v7"/>',
 'sale-cancel':'<circle cx="12" cy="12" r="9"/><path d="m9 9 6 6M15 9l-6 6"/>',
 'return-search':'<path d="M9 14 4 9l5-5M4 9h9a7 7 0 0 1 0 14h-3"/>',
 'return-items':'<path d="M9 6h11M9 12h11M9 18h11M4.5 6l1 1 2-2M4.5 12l1 1 2-2M4.5 18l1 1 2-2"/>',
 'return-payment':'<rect x="3" y="6" width="18" height="13" rx="2.5"/><path d="M3 10.5h18M7 15.5h4M17.5 15.5h.01"/>',
  'fo-signin': '<circle cx="8" cy="15" r="4.5"/><path d="m11.2 11.8 8-8M17 6l3 3"/>',
  'fo-nav': '<path d="m12 3 2.7 5.6 6.1.8-4.5 4.2 1.1 6L12 16.7 6.6 19.6l1.1-6L3.2 9.4l6.1-.8Z"/>',
  'balances-open': '<path d="M4 5h16M4 12h16M4 19h16M8 5v14M16 5v14"/>',
  'balances-columns': '<path d="M5 4v16M12 4v16M19 4v16M3 8h18"/>',
  'balances-filter': '<path d="M4 5h16l-6 7v6l-4 2v-8Z"/>',
  'balances-export': '<path d="M12 4v11M7 11l5 5 5-5M5 20h14"/>',
  'transfer-create': '<path d="M4 8h13M13 4l4 4-4 4M20 16H7M11 12l-4 4 4 4"/>',
  'transfer-items-ship': '<path d="M3 8h11v9H3zM14 11h4l3 3v3h-7z"/><circle cx="7" cy="19" r="1.6"/><circle cx="17" cy="19" r="1.6"/>',
  'outbound-verify': '<circle cx="12" cy="12" r="9"/><path d="m8.5 12.5 2.5 2.5 4.5-5"/>',
  'transfer-print': '<path d="M7 8V4h10v4M5 8h14a2 2 0 0 1 2 2v6h-4M3 16v-6a2 2 0 0 1 2-2M7 14h10v7H7Z"/>',
  'sellers-day': '<rect x="4" y="5" width="16" height="15" rx="2"/><path d="M4 10h16M8 3v4M16 3v4M8 15h3"/>',
  'sellers-store': '<path d="M4 10 5.5 4h13L20 10M4 10a3 3 0 0 0 6 0 3 3 0 0 0 4 0 3 3 0 0 0 6 0M6 13v7h12v-7"/>',
  'tamara-movements': '<rect x="3" y="6" width="18" height="13" rx="2.5"/><path d="M3 10.5h18M7 15.5h4"/>',
  'deposits-journal': '<path d="M6 3h13v18H6zM6 3v18M10 8h6M10 12h6"/>',
  'deposits-cash-line': '<rect x="3" y="7" width="18" height="11" rx="2"/><circle cx="12" cy="12.5" r="3"/>',
  'deposits-cheque': '<rect x="3" y="6" width="18" height="12" rx="2"/><path d="M7 11h7M7 15h4"/>',
  'deposits-status': '<path d="M5 12h4l2-5 3 10 2-5h3"/>',
  'testers-journal': '<path d="M10 3h4M11 3v4l-2 3v10a1.5 1.5 0 0 0 1.5 1.5h3A1.5 1.5 0 0 0 15 20V10l-2-3V3M9 14h6"/>',
  'testers-line': '<path d="M5 5v14M9 5v14M12 5v14M16 5v14M20 5v14"/>',
  'testers-approve': '<path d="m4.5 12.5 5 5 10-11"/>',
};

export default function TopicIcon({ slug }: { slug: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      dangerouslySetInnerHTML={{
        __html: ICON_PATHS[slug] || ICON_PATHS['home-tour'],
      }}
    />
  );
}

export function CheckIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="3"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="m4.5 12.5 5 5 10-11" />
    </svg>
  );
}
