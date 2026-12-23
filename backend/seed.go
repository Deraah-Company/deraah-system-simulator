package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Seed content for the 25 real course topics, extracted from the approved
// prototype (prototype/index.html + prototype/batches/*.js, whose narration
// texts also live in prototype/narration/*.md). topics.json carries each
// topic's steps: guide (narration text), task (practice instruction) and
// the simulator target (screen type, element act, example input, state).
//
//go:embed seed/topics.json
var seedTopicsJSON []byte

// Narration clips recorded so far (AI Studio) for the first topic,
// open-shift. To add voice for another topic later: drop its clips under
// seed/voice/<slug>-step<N>.mp3, embed them here, and extend
// seedVoiceClips below — or upload via POST /api/topics/{id}/uploads,
// which links the file to the step the same way.
//
//go:embed seed/voice/step1.mp3 seed/voice/step2.mp3 seed/voice/step3.mp3 seed/voice/step4.mp3
//go:embed seed/voice/step5.mp3 seed/voice/step6.mp3 seed/voice/step7.mp3 seed/voice/step8.mp3
//go:embed seed/voice/close-shift-1.mp3 seed/voice/close-shift-2.mp3 seed/voice/close-shift-3.mp3 seed/voice/close-shift-4.mp3
//go:embed seed/voice/xz-1.mp3 seed/voice/xz-2.mp3 seed/voice/xz-3.mp3 seed/voice/xz-4.mp3 seed/voice/xz-5.mp3 seed/voice/xz-6.mp3 seed/voice/xz-7.mp3
//go:embed seed/voice/change-pass-1.mp3 seed/voice/change-pass-2.mp3 seed/voice/change-pass-3.mp3 seed/voice/change-pass-4.mp3 seed/voice/change-pass-5.mp3 seed/voice/change-pass-6.mp3 seed/voice/change-pass-7.mp3
//go:embed seed/voice/hw-station-1.mp3 seed/voice/hw-station-2.mp3 seed/voice/hw-station-3.mp3 seed/voice/hw-station-4.mp3 seed/voice/hw-station-5.mp3 seed/voice/hw-station-6.mp3
//go:embed seed/voice/home-tour-1.mp3 seed/voice/home-tour-2.mp3 seed/voice/home-tour-3.mp3 seed/voice/home-tour-4.mp3 seed/voice/home-tour-5.mp3 seed/voice/home-tour-6.mp3 seed/voice/home-tour-7.mp3 seed/voice/home-tour-8.mp3 seed/voice/home-tour-9.mp3 seed/voice/home-tour-10.mp3
//go:embed seed/voice/mgr-links-1.mp3 seed/voice/mgr-links-2.mp3 seed/voice/mgr-links-3.mp3 seed/voice/mgr-links-4.mp3 seed/voice/mgr-links-5.mp3 seed/voice/mgr-links-6.mp3 seed/voice/mgr-links-7.mp3 seed/voice/mgr-links-8.mp3
//go:embed seed/voice/price-check-1.mp3 seed/voice/price-check-2.mp3 seed/voice/price-check-3.mp3 seed/voice/price-check-4.mp3 seed/voice/price-check-5.mp3 seed/voice/price-check-6.mp3
//go:embed seed/voice/stock-search-1.mp3 seed/voice/stock-search-2.mp3 seed/voice/stock-search-3.mp3 seed/voice/stock-search-4.mp3 seed/voice/stock-search-5.mp3 seed/voice/stock-search-6.mp3
//go:embed seed/voice/invoices-1.mp3 seed/voice/invoices-2.mp3 seed/voice/invoices-3.mp3 seed/voice/invoices-4.mp3 seed/voice/invoices-5.mp3 seed/voice/invoices-6.mp3
//go:embed seed/voice/reports-1.mp3 seed/voice/reports-2.mp3 seed/voice/reports-3.mp3 seed/voice/reports-4.mp3 seed/voice/reports-5.mp3 seed/voice/reports-6.mp3 seed/voice/reports-7.mp3 seed/voice/reports-8.mp3 seed/voice/reports-9.mp3 seed/voice/reports-10.mp3
//go:embed seed/voice/transfers-1.mp3 seed/voice/transfers-2.mp3 seed/voice/transfers-3.mp3 seed/voice/transfers-4.mp3 seed/voice/transfers-5.mp3 seed/voice/transfers-6.mp3 seed/voice/transfers-7.mp3
//go:embed seed/voice/sale-start-1.mp3 seed/voice/sale-start-2.mp3 seed/voice/sale-start-3.mp3 seed/voice/sale-start-4.mp3
//go:embed seed/voice/sale-product-1.mp3 seed/voice/sale-product-2.mp3 seed/voice/sale-product-3.mp3 seed/voice/sale-product-4.mp3
//go:embed seed/voice/sale-customer-1.mp3 seed/voice/sale-customer-2.mp3 seed/voice/sale-customer-3.mp3 seed/voice/sale-customer-4.mp3 seed/voice/sale-customer-5.mp3 seed/voice/sale-customer-6.mp3 seed/voice/sale-customer-7.mp3
//go:embed seed/voice/sale-qty-1.mp3 seed/voice/sale-qty-2.mp3 seed/voice/sale-qty-3.mp3 seed/voice/sale-qty-4.mp3
//go:embed seed/voice/sale-coupon-1.mp3 seed/voice/sale-coupon-2.mp3 seed/voice/sale-coupon-3.mp3 seed/voice/sale-coupon-4.mp3
//go:embed seed/voice/sale-cash-1.mp3 seed/voice/sale-cash-2.mp3 seed/voice/sale-cash-3.mp3 seed/voice/sale-cash-4.mp3 seed/voice/sale-cash-5.mp3
//go:embed seed/voice/sale-qitaf-1.mp3 seed/voice/sale-qitaf-2.mp3 seed/voice/sale-qitaf-3.mp3 seed/voice/sale-qitaf-4.mp3 seed/voice/sale-qitaf-5.mp3 seed/voice/sale-qitaf-6.mp3 seed/voice/sale-qitaf-7.mp3 seed/voice/sale-qitaf-8.mp3
//go:embed seed/voice/sale-tamara-1.mp3 seed/voice/sale-tamara-2.mp3 seed/voice/sale-tamara-3.mp3 seed/voice/sale-tamara-4.mp3 seed/voice/sale-tamara-5.mp3 seed/voice/sale-tamara-6.mp3 seed/voice/sale-tamara-7.mp3
//go:embed seed/voice/sale-hold-1.mp3 seed/voice/sale-hold-2.mp3 seed/voice/sale-hold-3.mp3 seed/voice/sale-hold-4.mp3
//go:embed seed/voice/sale-cancel-1.mp3 seed/voice/sale-cancel-2.mp3 seed/voice/sale-cancel-3.mp3 seed/voice/sale-cancel-4.mp3
//go:embed seed/voice/return-search-1.mp3 seed/voice/return-search-2.mp3 seed/voice/return-search-3.mp3 seed/voice/return-search-4.mp3
//go:embed seed/voice/return-items-1.mp3 seed/voice/return-items-2.mp3 seed/voice/return-items-3.mp3 seed/voice/return-items-4.mp3 seed/voice/return-items-5.mp3 seed/voice/return-items-6.mp3 seed/voice/return-items-7.mp3
//go:embed seed/voice/return-payment-1.mp3 seed/voice/return-payment-2.mp3 seed/voice/return-payment-3.mp3 seed/voice/return-payment-4.mp3 seed/voice/return-payment-5.mp3 seed/voice/return-payment-6.mp3
//go:embed seed/voice/intro-open-shift.mp3 seed/voice/intro-close-shift.mp3 seed/voice/intro-xz.mp3 seed/voice/intro-home-tour.mp3 seed/voice/intro-change-pass.mp3
//go:embed seed/voice/intro-mgr-links.mp3 seed/voice/intro-hw-station.mp3 seed/voice/intro-price-check.mp3 seed/voice/intro-stock-search.mp3 seed/voice/intro-invoices.mp3
//go:embed seed/voice/intro-reports.mp3 seed/voice/intro-transfers.mp3 seed/voice/intro-sale-start.mp3 seed/voice/intro-sale-product.mp3 seed/voice/intro-sale-customer.mp3
//go:embed seed/voice/intro-sale-qty.mp3 seed/voice/intro-sale-coupon.mp3 seed/voice/intro-sale-cash.mp3 seed/voice/intro-sale-qitaf.mp3 seed/voice/intro-sale-tamara.mp3
//go:embed seed/voice/intro-sale-hold.mp3 seed/voice/intro-sale-cancel.mp3 seed/voice/intro-return-search.mp3 seed/voice/intro-return-items.mp3 seed/voice/intro-return-payment.mp3
//go:embed seed/voice/intro-fo-signin.mp3 seed/voice/intro-fo-nav.mp3 seed/voice/intro-balances-open.mp3 seed/voice/intro-balances-columns.mp3 seed/voice/intro-balances-filter.mp3
//go:embed seed/voice/intro-balances-export.mp3 seed/voice/intro-transfer-create.mp3 seed/voice/intro-transfer-items-ship.mp3 seed/voice/intro-outbound-verify.mp3 seed/voice/intro-transfer-print.mp3
//go:embed seed/voice/intro-sellers-day.mp3 seed/voice/intro-sellers-store.mp3 seed/voice/intro-tamara-movements.mp3 seed/voice/intro-deposits-journal.mp3 seed/voice/intro-deposits-cash-line.mp3
//go:embed seed/voice/intro-deposits-cheque.mp3 seed/voice/intro-deposits-status.mp3 seed/voice/intro-testers-journal.mp3 seed/voice/intro-testers-line.mp3 seed/voice/intro-testers-approve.mp3
//go:embed seed/voice/fo-signin-1.mp3 seed/voice/fo-signin-2.mp3 seed/voice/fo-signin-3.mp3 seed/voice/fo-signin-4.mp3 seed/voice/fo-signin-5.mp3
//go:embed seed/voice/fo-nav-1.mp3 seed/voice/fo-nav-2.mp3 seed/voice/fo-nav-3.mp3 seed/voice/fo-nav-4.mp3 seed/voice/fo-nav-5.mp3 seed/voice/fo-nav-6.mp3
//go:embed seed/voice/balances-open-1.mp3 seed/voice/balances-open-2.mp3 seed/voice/balances-open-3.mp3 seed/voice/balances-open-4.mp3 seed/voice/balances-open-5.mp3
//go:embed seed/voice/balances-columns-1.mp3 seed/voice/balances-columns-2.mp3 seed/voice/balances-columns-3.mp3 seed/voice/balances-columns-4.mp3 seed/voice/balances-columns-5.mp3 seed/voice/balances-columns-6.mp3
//go:embed seed/voice/balances-filter-1.mp3 seed/voice/balances-filter-2.mp3 seed/voice/balances-filter-3.mp3 seed/voice/balances-filter-4.mp3 seed/voice/balances-filter-5.mp3 seed/voice/balances-filter-6.mp3 seed/voice/balances-filter-7.mp3
//go:embed seed/voice/balances-export-1.mp3 seed/voice/balances-export-2.mp3 seed/voice/balances-export-3.mp3 seed/voice/balances-export-4.mp3 seed/voice/balances-export-5.mp3
//go:embed seed/voice/transfer-create-1.mp3 seed/voice/transfer-create-2.mp3 seed/voice/transfer-create-3.mp3 seed/voice/transfer-create-4.mp3 seed/voice/transfer-create-5.mp3 seed/voice/transfer-create-6.mp3 seed/voice/transfer-create-7.mp3 seed/voice/transfer-create-8.mp3
//go:embed seed/voice/transfer-items-ship-1.mp3 seed/voice/transfer-items-ship-2.mp3 seed/voice/transfer-items-ship-3.mp3 seed/voice/transfer-items-ship-4.mp3 seed/voice/transfer-items-ship-5.mp3 seed/voice/transfer-items-ship-6.mp3 seed/voice/transfer-items-ship-7.mp3 seed/voice/transfer-items-ship-8.mp3
//go:embed seed/voice/outbound-verify-1.mp3 seed/voice/outbound-verify-2.mp3 seed/voice/outbound-verify-3.mp3 seed/voice/outbound-verify-4.mp3 seed/voice/outbound-verify-5.mp3
//go:embed seed/voice/transfer-print-1.mp3 seed/voice/transfer-print-2.mp3 seed/voice/transfer-print-3.mp3 seed/voice/transfer-print-4.mp3 seed/voice/transfer-print-5.mp3 seed/voice/transfer-print-6.mp3 seed/voice/transfer-print-7.mp3 seed/voice/transfer-print-8.mp3
//go:embed seed/voice/sellers-day-1.mp3 seed/voice/sellers-day-2.mp3 seed/voice/sellers-day-3.mp3 seed/voice/sellers-day-4.mp3 seed/voice/sellers-day-5.mp3
//go:embed seed/voice/sellers-store-1.mp3 seed/voice/sellers-store-2.mp3 seed/voice/sellers-store-3.mp3 seed/voice/sellers-store-4.mp3 seed/voice/sellers-store-5.mp3
//go:embed seed/voice/tamara-movements-1.mp3 seed/voice/tamara-movements-2.mp3 seed/voice/tamara-movements-3.mp3 seed/voice/tamara-movements-4.mp3 seed/voice/tamara-movements-5.mp3
//go:embed seed/voice/deposits-journal-1.mp3 seed/voice/deposits-journal-2.mp3 seed/voice/deposits-journal-3.mp3 seed/voice/deposits-journal-4.mp3 seed/voice/deposits-journal-5.mp3 seed/voice/deposits-journal-6.mp3 seed/voice/deposits-journal-7.mp3 seed/voice/deposits-journal-8.mp3
//go:embed seed/voice/deposits-cash-line-1.mp3 seed/voice/deposits-cash-line-2.mp3 seed/voice/deposits-cash-line-3.mp3 seed/voice/deposits-cash-line-4.mp3 seed/voice/deposits-cash-line-5.mp3 seed/voice/deposits-cash-line-6.mp3 seed/voice/deposits-cash-line-7.mp3 seed/voice/deposits-cash-line-8.mp3
//go:embed seed/voice/deposits-cheque-1.mp3 seed/voice/deposits-cheque-2.mp3 seed/voice/deposits-cheque-3.mp3 seed/voice/deposits-cheque-4.mp3 seed/voice/deposits-cheque-5.mp3 seed/voice/deposits-cheque-6.mp3 seed/voice/deposits-cheque-7.mp3 seed/voice/deposits-cheque-8.mp3
//go:embed seed/voice/deposits-status-1.mp3 seed/voice/deposits-status-2.mp3 seed/voice/deposits-status-3.mp3 seed/voice/deposits-status-4.mp3 seed/voice/deposits-status-5.mp3 seed/voice/deposits-status-6.mp3
//go:embed seed/voice/testers-journal-1.mp3 seed/voice/testers-journal-2.mp3 seed/voice/testers-journal-3.mp3 seed/voice/testers-journal-4.mp3 seed/voice/testers-journal-5.mp3 seed/voice/testers-journal-6.mp3
//go:embed seed/voice/testers-line-1.mp3 seed/voice/testers-line-2.mp3 seed/voice/testers-line-3.mp3 seed/voice/testers-line-4.mp3 seed/voice/testers-line-5.mp3 seed/voice/testers-line-6.mp3 seed/voice/testers-line-7.mp3 seed/voice/testers-line-8.mp3
//go:embed seed/voice/testers-approve-1.mp3 seed/voice/testers-approve-2.mp3 seed/voice/testers-approve-3.mp3 seed/voice/testers-approve-4.mp3 seed/voice/testers-approve-5.mp3 seed/voice/testers-approve-6.mp3 seed/voice/testers-approve-7.mp3 seed/voice/testers-approve-8.mp3 seed/voice/testers-approve-9.mp3
var seedVoiceFS embed.FS

// seedVoiceClips maps topic slug -> step sort_order (1-based) -> embedded path.
var seedVoiceClips = map[string]map[int]string{
	"open-shift": {
		1: "seed/voice/step1.mp3",
		2: "seed/voice/step2.mp3",
		3: "seed/voice/step3.mp3",
		4: "seed/voice/step4.mp3",
		5: "seed/voice/step5.mp3",
		6: "seed/voice/step6.mp3",
		7: "seed/voice/step7.mp3",
		8: "seed/voice/step8.mp3",
	},
	"close-shift": {
		1: "seed/voice/close-shift-1.mp3",
		2: "seed/voice/close-shift-2.mp3",
		3: "seed/voice/close-shift-3.mp3",
		4: "seed/voice/close-shift-4.mp3",
	},
	"xz": {
		1: "seed/voice/xz-1.mp3",
		2: "seed/voice/xz-2.mp3",
		3: "seed/voice/xz-3.mp3",
		4: "seed/voice/xz-4.mp3",
		5: "seed/voice/xz-5.mp3",
		6: "seed/voice/xz-6.mp3",
		7: "seed/voice/xz-7.mp3",
	},
	"change-pass": {
		1: "seed/voice/change-pass-1.mp3",
		2: "seed/voice/change-pass-2.mp3",
		3: "seed/voice/change-pass-3.mp3",
		4: "seed/voice/change-pass-4.mp3",
		5: "seed/voice/change-pass-5.mp3",
		6: "seed/voice/change-pass-6.mp3",
		7: "seed/voice/change-pass-7.mp3",
	},
	"hw-station": {
		1: "seed/voice/hw-station-1.mp3",
		2: "seed/voice/hw-station-2.mp3",
		3: "seed/voice/hw-station-3.mp3",
		4: "seed/voice/hw-station-4.mp3",
		5: "seed/voice/hw-station-5.mp3",
		6: "seed/voice/hw-station-6.mp3",
	},
	"home-tour": {
		1:  "seed/voice/home-tour-1.mp3",
		2:  "seed/voice/home-tour-2.mp3",
		3:  "seed/voice/home-tour-3.mp3",
		4:  "seed/voice/home-tour-4.mp3",
		5:  "seed/voice/home-tour-5.mp3",
		6:  "seed/voice/home-tour-6.mp3",
		7:  "seed/voice/home-tour-7.mp3",
		8:  "seed/voice/home-tour-8.mp3",
		9:  "seed/voice/home-tour-9.mp3",
		10: "seed/voice/home-tour-10.mp3",
	},
	"mgr-links": {
		1: "seed/voice/mgr-links-1.mp3",
		2: "seed/voice/mgr-links-2.mp3",
		3: "seed/voice/mgr-links-3.mp3",
		4: "seed/voice/mgr-links-4.mp3",
		5: "seed/voice/mgr-links-5.mp3",
		6: "seed/voice/mgr-links-6.mp3",
		7: "seed/voice/mgr-links-7.mp3",
		8: "seed/voice/mgr-links-8.mp3",
	},
	"price-check": {
		1: "seed/voice/price-check-1.mp3",
		2: "seed/voice/price-check-2.mp3",
		3: "seed/voice/price-check-3.mp3",
		4: "seed/voice/price-check-4.mp3",
		5: "seed/voice/price-check-5.mp3",
		6: "seed/voice/price-check-6.mp3",
	},
	"stock-search": {
		1: "seed/voice/stock-search-1.mp3",
		2: "seed/voice/stock-search-2.mp3",
		3: "seed/voice/stock-search-3.mp3",
		4: "seed/voice/stock-search-4.mp3",
		5: "seed/voice/stock-search-5.mp3",
		6: "seed/voice/stock-search-6.mp3",
	},
	"invoices": {
		1: "seed/voice/invoices-1.mp3",
		2: "seed/voice/invoices-2.mp3",
		3: "seed/voice/invoices-3.mp3",
		4: "seed/voice/invoices-4.mp3",
		5: "seed/voice/invoices-5.mp3",
		6: "seed/voice/invoices-6.mp3",
	},
	"reports": {
		1:  "seed/voice/reports-1.mp3",
		2:  "seed/voice/reports-2.mp3",
		3:  "seed/voice/reports-3.mp3",
		4:  "seed/voice/reports-4.mp3",
		5:  "seed/voice/reports-5.mp3",
		6:  "seed/voice/reports-6.mp3",
		7:  "seed/voice/reports-7.mp3",
		8:  "seed/voice/reports-8.mp3",
		9:  "seed/voice/reports-9.mp3",
		10: "seed/voice/reports-10.mp3",
	},
	"transfers": {
		1: "seed/voice/transfers-1.mp3",
		2: "seed/voice/transfers-2.mp3",
		3: "seed/voice/transfers-3.mp3",
		4: "seed/voice/transfers-4.mp3",
		5: "seed/voice/transfers-5.mp3",
		6: "seed/voice/transfers-6.mp3",
		7: "seed/voice/transfers-7.mp3",
	},
	"sale-start": {
		1: "seed/voice/sale-start-1.mp3",
		2: "seed/voice/sale-start-2.mp3",
		3: "seed/voice/sale-start-3.mp3",
		4: "seed/voice/sale-start-4.mp3",
	},
	"sale-product": {
		1: "seed/voice/sale-product-1.mp3",
		2: "seed/voice/sale-product-2.mp3",
		3: "seed/voice/sale-product-3.mp3",
		4: "seed/voice/sale-product-4.mp3",
	},
	"sale-customer": {
		1: "seed/voice/sale-customer-1.mp3",
		2: "seed/voice/sale-customer-2.mp3",
		3: "seed/voice/sale-customer-3.mp3",
		4: "seed/voice/sale-customer-4.mp3",
		5: "seed/voice/sale-customer-5.mp3",
		6: "seed/voice/sale-customer-6.mp3",
		7: "seed/voice/sale-customer-7.mp3",
	},
	"sale-qty": {
		1: "seed/voice/sale-qty-1.mp3",
		2: "seed/voice/sale-qty-2.mp3",
		3: "seed/voice/sale-qty-3.mp3",
		4: "seed/voice/sale-qty-4.mp3",
	},
	"sale-coupon": {
		1: "seed/voice/sale-coupon-1.mp3",
		2: "seed/voice/sale-coupon-2.mp3",
		3: "seed/voice/sale-coupon-3.mp3",
		4: "seed/voice/sale-coupon-4.mp3",
	},
	"sale-cash": {
		1: "seed/voice/sale-cash-1.mp3",
		2: "seed/voice/sale-cash-2.mp3",
		3: "seed/voice/sale-cash-3.mp3",
		4: "seed/voice/sale-cash-4.mp3",
		5: "seed/voice/sale-cash-5.mp3",
	},
	"sale-qitaf": {
		1: "seed/voice/sale-qitaf-1.mp3",
		2: "seed/voice/sale-qitaf-2.mp3",
		3: "seed/voice/sale-qitaf-3.mp3",
		4: "seed/voice/sale-qitaf-4.mp3",
		5: "seed/voice/sale-qitaf-5.mp3",
		6: "seed/voice/sale-qitaf-6.mp3",
		7: "seed/voice/sale-qitaf-7.mp3",
		8: "seed/voice/sale-qitaf-8.mp3",
	},
	"sale-tamara": {
		1: "seed/voice/sale-tamara-1.mp3",
		2: "seed/voice/sale-tamara-2.mp3",
		3: "seed/voice/sale-tamara-3.mp3",
		4: "seed/voice/sale-tamara-4.mp3",
		5: "seed/voice/sale-tamara-5.mp3",
		6: "seed/voice/sale-tamara-6.mp3",
		7: "seed/voice/sale-tamara-7.mp3",
	},
	"sale-hold": {
		1: "seed/voice/sale-hold-1.mp3",
		2: "seed/voice/sale-hold-2.mp3",
		3: "seed/voice/sale-hold-3.mp3",
		4: "seed/voice/sale-hold-4.mp3",
	},
	"sale-cancel": {
		1: "seed/voice/sale-cancel-1.mp3",
		2: "seed/voice/sale-cancel-2.mp3",
		3: "seed/voice/sale-cancel-3.mp3",
		4: "seed/voice/sale-cancel-4.mp3",
	},
	"return-search": {
		1: "seed/voice/return-search-1.mp3",
		2: "seed/voice/return-search-2.mp3",
		3: "seed/voice/return-search-3.mp3",
		4: "seed/voice/return-search-4.mp3",
	},
	"return-items": {
		1: "seed/voice/return-items-1.mp3",
		2: "seed/voice/return-items-2.mp3",
		3: "seed/voice/return-items-3.mp3",
		4: "seed/voice/return-items-4.mp3",
		5: "seed/voice/return-items-5.mp3",
		6: "seed/voice/return-items-6.mp3",
		7: "seed/voice/return-items-7.mp3",
	},
	"return-payment": {
		1: "seed/voice/return-payment-1.mp3",
		2: "seed/voice/return-payment-2.mp3",
		3: "seed/voice/return-payment-3.mp3",
		4: "seed/voice/return-payment-4.mp3",
		5: "seed/voice/return-payment-5.mp3",
		6: "seed/voice/return-payment-6.mp3",
	},
	"fo-signin": {
		1: "seed/voice/fo-signin-1.mp3",
		2: "seed/voice/fo-signin-2.mp3",
		3: "seed/voice/fo-signin-3.mp3",
		4: "seed/voice/fo-signin-4.mp3",
		5: "seed/voice/fo-signin-5.mp3",
	},
	"fo-nav": {
		1: "seed/voice/fo-nav-1.mp3",
		2: "seed/voice/fo-nav-2.mp3",
		3: "seed/voice/fo-nav-3.mp3",
		4: "seed/voice/fo-nav-4.mp3",
		5: "seed/voice/fo-nav-5.mp3",
		6: "seed/voice/fo-nav-6.mp3",
	},
	"balances-open": {
		1: "seed/voice/balances-open-1.mp3",
		2: "seed/voice/balances-open-2.mp3",
		3: "seed/voice/balances-open-3.mp3",
		4: "seed/voice/balances-open-4.mp3",
		5: "seed/voice/balances-open-5.mp3",
	},
	"balances-columns": {
		1: "seed/voice/balances-columns-1.mp3",
		2: "seed/voice/balances-columns-2.mp3",
		3: "seed/voice/balances-columns-3.mp3",
		4: "seed/voice/balances-columns-4.mp3",
		5: "seed/voice/balances-columns-5.mp3",
		6: "seed/voice/balances-columns-6.mp3",
	},
	"balances-filter": {
		1: "seed/voice/balances-filter-1.mp3",
		2: "seed/voice/balances-filter-2.mp3",
		3: "seed/voice/balances-filter-3.mp3",
		4: "seed/voice/balances-filter-4.mp3",
		5: "seed/voice/balances-filter-5.mp3",
		6: "seed/voice/balances-filter-6.mp3",
		7: "seed/voice/balances-filter-7.mp3",
	},
	"balances-export": {
		1: "seed/voice/balances-export-1.mp3",
		2: "seed/voice/balances-export-2.mp3",
		3: "seed/voice/balances-export-3.mp3",
		4: "seed/voice/balances-export-4.mp3",
		5: "seed/voice/balances-export-5.mp3",
	},
	"transfer-create": {
		1: "seed/voice/transfer-create-1.mp3",
		2: "seed/voice/transfer-create-2.mp3",
		3: "seed/voice/transfer-create-3.mp3",
		4: "seed/voice/transfer-create-4.mp3",
		5: "seed/voice/transfer-create-5.mp3",
		6: "seed/voice/transfer-create-6.mp3",
		7: "seed/voice/transfer-create-7.mp3",
		8: "seed/voice/transfer-create-8.mp3",
	},
	"transfer-items-ship": {
		1: "seed/voice/transfer-items-ship-1.mp3",
		2: "seed/voice/transfer-items-ship-2.mp3",
		3: "seed/voice/transfer-items-ship-3.mp3",
		4: "seed/voice/transfer-items-ship-4.mp3",
		5: "seed/voice/transfer-items-ship-5.mp3",
		6: "seed/voice/transfer-items-ship-6.mp3",
		7: "seed/voice/transfer-items-ship-7.mp3",
		8: "seed/voice/transfer-items-ship-8.mp3",
	},
	"outbound-verify": {
		1: "seed/voice/outbound-verify-1.mp3",
		2: "seed/voice/outbound-verify-2.mp3",
		3: "seed/voice/outbound-verify-3.mp3",
		4: "seed/voice/outbound-verify-4.mp3",
		5: "seed/voice/outbound-verify-5.mp3",
	},
	"transfer-print": {
		1: "seed/voice/transfer-print-1.mp3",
		2: "seed/voice/transfer-print-2.mp3",
		3: "seed/voice/transfer-print-3.mp3",
		4: "seed/voice/transfer-print-4.mp3",
		5: "seed/voice/transfer-print-5.mp3",
		6: "seed/voice/transfer-print-6.mp3",
		7: "seed/voice/transfer-print-7.mp3",
		8: "seed/voice/transfer-print-8.mp3",
	},
	"sellers-day": {
		1: "seed/voice/sellers-day-1.mp3",
		2: "seed/voice/sellers-day-2.mp3",
		3: "seed/voice/sellers-day-3.mp3",
		4: "seed/voice/sellers-day-4.mp3",
		5: "seed/voice/sellers-day-5.mp3",
	},
	"sellers-store": {
		1: "seed/voice/sellers-store-1.mp3",
		2: "seed/voice/sellers-store-2.mp3",
		3: "seed/voice/sellers-store-3.mp3",
		4: "seed/voice/sellers-store-4.mp3",
		5: "seed/voice/sellers-store-5.mp3",
	},
	"tamara-movements": {
		1: "seed/voice/tamara-movements-1.mp3",
		2: "seed/voice/tamara-movements-2.mp3",
		3: "seed/voice/tamara-movements-3.mp3",
		4: "seed/voice/tamara-movements-4.mp3",
		5: "seed/voice/tamara-movements-5.mp3",
	},
	"deposits-journal": {
		1: "seed/voice/deposits-journal-1.mp3",
		2: "seed/voice/deposits-journal-2.mp3",
		3: "seed/voice/deposits-journal-3.mp3",
		4: "seed/voice/deposits-journal-4.mp3",
		5: "seed/voice/deposits-journal-5.mp3",
		6: "seed/voice/deposits-journal-6.mp3",
		7: "seed/voice/deposits-journal-7.mp3",
		8: "seed/voice/deposits-journal-8.mp3",
	},
	"deposits-cash-line": {
		1: "seed/voice/deposits-cash-line-1.mp3",
		2: "seed/voice/deposits-cash-line-2.mp3",
		3: "seed/voice/deposits-cash-line-3.mp3",
		4: "seed/voice/deposits-cash-line-4.mp3",
		5: "seed/voice/deposits-cash-line-5.mp3",
		6: "seed/voice/deposits-cash-line-6.mp3",
		7: "seed/voice/deposits-cash-line-7.mp3",
		8: "seed/voice/deposits-cash-line-8.mp3",
	},
	"deposits-cheque": {
		1: "seed/voice/deposits-cheque-1.mp3",
		2: "seed/voice/deposits-cheque-2.mp3",
		3: "seed/voice/deposits-cheque-3.mp3",
		4: "seed/voice/deposits-cheque-4.mp3",
		5: "seed/voice/deposits-cheque-5.mp3",
		6: "seed/voice/deposits-cheque-6.mp3",
		7: "seed/voice/deposits-cheque-7.mp3",
		8: "seed/voice/deposits-cheque-8.mp3",
	},
	"deposits-status": {
		1: "seed/voice/deposits-status-1.mp3",
		2: "seed/voice/deposits-status-2.mp3",
		3: "seed/voice/deposits-status-3.mp3",
		4: "seed/voice/deposits-status-4.mp3",
		5: "seed/voice/deposits-status-5.mp3",
		6: "seed/voice/deposits-status-6.mp3",
	},
	"testers-journal": {
		1: "seed/voice/testers-journal-1.mp3",
		2: "seed/voice/testers-journal-2.mp3",
		3: "seed/voice/testers-journal-3.mp3",
		4: "seed/voice/testers-journal-4.mp3",
		5: "seed/voice/testers-journal-5.mp3",
		6: "seed/voice/testers-journal-6.mp3",
	},
	"testers-line": {
		1: "seed/voice/testers-line-1.mp3",
		2: "seed/voice/testers-line-2.mp3",
		3: "seed/voice/testers-line-3.mp3",
		4: "seed/voice/testers-line-4.mp3",
		5: "seed/voice/testers-line-5.mp3",
		6: "seed/voice/testers-line-6.mp3",
		7: "seed/voice/testers-line-7.mp3",
		8: "seed/voice/testers-line-8.mp3",
	},
	"testers-approve": {
		1: "seed/voice/testers-approve-1.mp3",
		2: "seed/voice/testers-approve-2.mp3",
		3: "seed/voice/testers-approve-3.mp3",
		4: "seed/voice/testers-approve-4.mp3",
		5: "seed/voice/testers-approve-5.mp3",
		6: "seed/voice/testers-approve-6.mp3",
		7: "seed/voice/testers-approve-7.mp3",
		8: "seed/voice/testers-approve-8.mp3",
		9: "seed/voice/testers-approve-9.mp3",
	},
}

type seedStep struct {
	Guide string          `json:"guide"`
	Task  string          `json:"task"`
	Scr   string          `json:"scr"`
	Act   *string         `json:"act"`
	Type  *string         `json:"type"`
	State json.RawMessage `json:"state"`
}

type seedTopic struct {
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Group       string     `json:"group"`
	Icon        string     `json:"icon"`
	SortOrder   int        `json:"sortOrder"`
	Steps       []seedStep `json:"steps"`
}

// seedTopics upserts the 25 course topics and their steps. It is
// idempotent: re-running updates titles/descriptions/steps in place
// (matched by slug and sort_order) without duplicating rows or touching
// trainee progress. The old demo topic from the skeleton build is removed.
func seedTopics(ctx context.Context, pool *pgxpool.Pool, uploadDir string) error {
	var topics []seedTopic
	if err := json.Unmarshal(seedTopicsJSON, &topics); err != nil {
		return fmt.Errorf("parse seed topics: %w", err)
	}

	if _, err := pool.Exec(ctx, `DELETE FROM topics WHERE slug = 'demo-topic'`); err != nil {
		return err
	}

	totalSteps := 0
	for _, t := range topics {
		var topicID int64
		err := pool.QueryRow(ctx, `
			INSERT INTO topics (slug, title, description, group_name, icon, sort_order, is_published)
			VALUES ($1, $2, $3, $4, $5, $6, true)
			ON CONFLICT (slug) DO UPDATE SET
				title = EXCLUDED.title,
				description = EXCLUDED.description,
				group_name = EXCLUDED.group_name,
				icon = EXCLUDED.icon,
				sort_order = EXCLUDED.sort_order,
				is_published = true,
				updated_at = now()
			RETURNING id`,
			t.Slug, t.Title, t.Description, t.Group, t.Icon, t.SortOrder).Scan(&topicID)
		if err != nil {
			return fmt.Errorf("seed topic %s: %w", t.Slug, err)
		}

		for i, s := range t.Steps {
			target, err := json.Marshal(map[string]any{
				"scr":   s.Scr,
				"act":   s.Act,
				"type":  s.Type,
				"state": json.RawMessage(orEmptyObject(s.State)),
			})
			if err != nil {
				return err
			}
			title := s.Task
			if title == "" {
				title = "خطوة ختامية"
			}
			if _, err := pool.Exec(ctx, `
				INSERT INTO steps (topic_id, sort_order, title, instruction, narration_text, target)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (topic_id, sort_order) DO UPDATE SET
					title = EXCLUDED.title,
					instruction = EXCLUDED.instruction,
					narration_text = EXCLUDED.narration_text,
					target = EXCLUDED.target`,
				topicID, i+1, title, s.Task, s.Guide, target); err != nil {
				return fmt.Errorf("seed step %s/%d: %w", t.Slug, i+1, err)
			}
			totalSteps++
		}
		// Drop leftover steps if a topic ever shrinks in a future seed.
		if _, err := pool.Exec(ctx,
			`DELETE FROM steps WHERE topic_id = $1 AND sort_order > $2`,
			topicID, len(t.Steps)); err != nil {
			return err
		}

		if clips, ok := seedVoiceClips[t.Slug]; ok {
			if err := seedTopicVoice(ctx, pool, uploadDir, topicID, t.Slug, clips); err != nil {
				return err
			}
		}
	}
	log.Printf("seeded %d topics with %d steps", len(topics), totalSteps)
	return nil
}

func orEmptyObject(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`{}`)
	}
	return raw
}

// seedTopicVoice copies embedded narration clips into the uploads
// directory (the academy-data volume in Docker), records them in the
// files table and links each clip to its step's audio_file_id.
// Deterministic stored names make re-runs no-ops.
func seedTopicVoice(ctx context.Context, pool *pgxpool.Pool, uploadDir string, topicID int64, slug string, clips map[int]string) error {
	for sortOrder, embeddedPath := range clips {
		data, err := seedVoiceFS.ReadFile(embeddedPath)
		if err != nil {
			return err
		}
		storedName := fmt.Sprintf("seed-%s-step%d.mp3", slug, sortOrder)
		diskPath := filepath.Join(uploadDir, storedName)
		if info, err := os.Stat(diskPath); err != nil || info.Size() != int64(len(data)) {
			if err := os.WriteFile(diskPath, data, 0o644); err != nil {
				return fmt.Errorf("write voice clip %s: %w", storedName, err)
			}
		}

		var stepID int64
		if err := pool.QueryRow(ctx,
			`SELECT id FROM steps WHERE topic_id = $1 AND sort_order = $2`,
			topicID, sortOrder).Scan(&stepID); err != nil {
			return fmt.Errorf("voice clip step %s/%d: %w", slug, sortOrder, err)
		}

		var fileID int64
		err = pool.QueryRow(ctx, `
			INSERT INTO files (topic_id, step_id, kind, original_name, stored_name, mime_type, size_bytes)
			VALUES ($1, $2, 'audio', $3, $4, 'audio/mpeg', $5)
			ON CONFLICT (stored_name) DO UPDATE SET
				topic_id = EXCLUDED.topic_id,
				step_id = EXCLUDED.step_id,
				size_bytes = EXCLUDED.size_bytes
			RETURNING id`,
			topicID, stepID, filepath.Base(embeddedPath), storedName, len(data)).Scan(&fileID)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx,
			`UPDATE steps SET audio_file_id = $1 WHERE id = $2`, fileID, stepID); err != nil {
			return err
		}
	}
	return nil
}
