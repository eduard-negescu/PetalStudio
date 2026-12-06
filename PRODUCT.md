# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Go 1.27 + chi, templ + HTMX + Tailwind, GORM + PostgreSQL 16 (Docker), server-side sessions, GitHub OAuth, Stripe Checkout (test mode), WebSockets — per PLAN.md. Design mocks in this round are standalone HTML/CSS previews, not wired to the Go server.

## Users

Primary customer: people in Romania buying flowers and gifts online, often for an occasion (birthday, anniversary, thank-you, holiday), buying a bouquet as a gift rather than for themselves. They browse on phone and desktop, want to trust the shop, choose by occasion and price, and complete a Stripe checkout after logging in. Secondary: shop admin staff who manage catalog and order status from an `/admin` dashboard.

## Product Purpose

PetalStudio is a Romanian-language e-commerce site for a florist. It lets customers browse occasion-led bouquets, add a personalized kraft label for each bouquet, order for a delivery date with a card message, pay via Stripe Checkout, and track order status live; it lets staff manage products, categories, orders, and notifications. Success is a completed, paid, delivered order with a happy recipient.

## Positioning

A gift-first florist storefront, not a generic product catalog: every path is organized around the occasion and the recipient, with delivery scheduling, per-bouquet personalized labels ("etichete") and a handwritten-style card message as first-class parts of the purchase rather than afterthoughts.

## Operating Context

Browsing on mobile and desktop; occasion-led discovery (category/occasion/price filters); one personalized kraft label per bouquet (up to 60 characters); single currency RON stored in bani; checkout requires login; Stripe Checkout (test mode) plus a verified webhook; live order-status tracking for the customer and an admin dashboard with live notifications over WebSockets. Romanian is the only language.

## Capabilities and Constraints

Public: home, catalog with filters, product detail, cart, checkout, order-success. Auth: register/login/logout, GitHub OAuth. Customer: account, order history, live order tracking. Admin: dashboard, product/category CRUD, order status transitions pushed live. Cart and order lines carry a per-bouquet custom label; delivery date is required and the card message is optional. Security: CSRF, HttpOnly/Secure/SameSite cookies, bcrypt, signed Stripe webhooks, parameterized queries. Admin account is seeded.

## Brand Commitments

Tone: romantic and editorial, with the warmth of paper and kraft. The shop should feel like a considered, tasteful florist with a point of view — warm but refined, occasion-driven, premium without being cold. Language: Romanian throughout.

## Evidence on Hand

No real product photos, testimonials, reviews, prices, or shop data yet. Demo categories/products/admin user are produced by the seed command. Future work must not fabricate customer names, testimonials, or benchmarks; demo content is labeled synthetic.

## Product Principles

1. Lead with the occasion and the recipient, not the inventory.
2. Make trust visible: real-feeling photography, clear delivery promise, honest pricing in RON.
3. The card message, delivery date and per-bouquet label are part of the gift, not checkout friction.
4. Keep staff operations fast and legible; live status is the shared source of truth.
5. Restrained, editorial craft over decoration; warmth comes from color, type, and image, not from clutter.

## Accessibility & Inclusion

No product-specific requirement established beyond sensible web defaults (WCAG AA contrast, keyboard focus, responsive layout). Romanian copy only.
