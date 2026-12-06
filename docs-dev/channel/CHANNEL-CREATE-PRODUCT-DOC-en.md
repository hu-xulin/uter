# Channel Creation Product Document: Interaction and Product Logic

> Document type: Product specification (for product, engineering, QA, and operations)
> Source of truth: the real source tree of Uter `main` (inventory dated 2026-12-06), not a design proposal
> Companion document: see `CREATE-CHANNEL-SOP.md` in the same directory for operator steps; this document explains "why it is designed this way and how the system works"
> Language: the Chinese file is the master document; en / zh-TW / fr / ru / ja / vi translations are the same-named `-<lang>` files in this directory

---

## 1. Product Positioning and Core Goals

Channel creation connects an external AI provider (upstream) to the Uter gateway so that its models can be priced, routed, and billed. It solves four classes of problem:

1. **Connection**: safely enter the upstream address and credentials, support credentials managed in System Settings, and keep secrets out of the browser and logs.
2. **Model selection**: fetch models from the upstream catalogue and let a human explicitly choose the service scope (manual selection is the absolute boundary).
3. **Pricing**: fetch official and channel prices (read-only verification), configure sale-price rules and automatic-refresh cadence.
4. **Publishing**: activate a channel from draft to live only when all selected models have a unique, billable price row.

In one sentence: **creation is a transactional wizard that first accumulates a draft, then fills it in step by step, and finally passes a single gate before publishing; if any step fails the billing condition, the channel stays a draft and never goes live with incomplete prices.**

---

## 2. Roles, Entry Point, and Boundaries

- **Entry**: "Create channel" on the channel list → provider picker → six-step configuration drawer.
- **Permissions**: creation requires `ChannelSensitiveWrite`; read-only endpoints such as price preview require only `ChannelRead`.
- **Editing reuses the same wizard**: create and edit run the identical six steps; only the final action label differs ("Create channel" / "Update channel"). This guarantees a consistent UI branch for every channel type on both paths (`providerTargetFromChannelType` restores the provider target uniformly).
- **Provider targets (`ChannelProviderTarget`)**:
  - `builtin`: built-in channel types (OpenAI / Claude / Bailian / Ollama / Advanced Custom, etc.);
  - `plugin`: task-plugin channels;
  - `uterapi`: Uter.api (multiple credential slots, batch creation by billing group);
  - `uterroute`: Uter Route (catalogue-driven, full-model accounting).
- **Key boundary**: the browser only ever holds a masked key or an empty placeholder; the real key is held server-side in System Settings and backfilled when the draft is created.

---

## 3. The Six-Step Interaction Model

The wizard splits configuration into six sections (`channel-configuration.tsx`). Design intent: each step focuses on one class of decision, with independently verifiable and locatable state.

| Step | Name | User interaction | System product logic |
|---|---|---|---|
| 1 | Connect channel | Pick provider, enter name/key/group, autofill API address | Validate connection fields; backfill managed credentials from System Settings; decide multi-key mode |
| 2 | Fetch models | Click "Fetch from upstream", select models to serve | Different catalogue source per channel type; manual selection forms the absolute boundary |
| 3 | Fetch prices | View official/channel price comparison (read-only) | Live-fetch upstream prices + official-price priority-chain enrichment; show unavailable reasons, no writes |
| 4 | Configure prices | Choose price basis, basis type, pricing rule, enter value and "Apply" | Stage a batch-pricing rule snapshot; only explicit apply takes effect, preventing "filled but not saved" |
| 5 | Automatic updates | Set model-count strategy, two refresh intervals, click "Stage cadence"; keep enabled | Stage a scheduling snapshot; only explicit submission writes, tab switching does not lose it |
| 6 | Other settings | Routing, request processing, field passthrough, internal notes | Collect all advanced config in the `other` section, auto-classified by a field-to-section map |
| Final | Submit | Click "Create channel" | Draft → supplement config → write rules → atomic publish (see §6) |

**Step state**: each section has four states `idle / configured / ready / error`, derived from form values and validation errors by `getChannelConfigurationState`. The connection step becomes `ready` only when the name is non-empty, the type is valid, a key exists (or is managed), and there are no connection-field errors. An error lights up both the section and its block, used for focus jumping — the product implementation of "locate the error to the exact step".

---

## 4. Product Logic of Each Step

### 4.1 Step 1: Connect Channel

- **Provider selection**: option text carries a type number (e.g. `type #64 / #65 / #17`) because one display name may map to several channel types; the number disambiguates.
- **Managed credential backfill**: when the key or base URL is empty, the server (`applyChannelProviderCredentialsDetailed`) reads that provider's saved credentials from System Settings and backfills them, including Add Mode and multi-key mode — otherwise the draft would be created as single-key and would send newline-joined keys as one Authorization header, which is rejected.
- **Multi-key mode**: `IsMultiKey` is decided at draft creation to avoid "create then patch" drift.
- **Idempotency key**: a stable key for the wizard lifecycle; a retried submit reuses the same channels and never duplicates them.

### 4.2 Step 2: Fetch Models

- **Catalogue source by channel type**:
  - Uter.api: `/v1/models` lists every model visible to the key, but **only models whose `enable_groups` match the chosen billing group have a channel price**;
  - Uter Route: the pricing catalogue `/api/pricing` is authoritative; a bare `/v1/models` is forbidden;
  - Bailian: distinguishes ordinary upstream models from plugin extensions; both must be selected.
- **Manual selection is the absolute boundary**: the selected-model list is the single source of truth for "what this channel serves". Automatic / scheduled / catalogue sync may only update attributes of selected models, never add or remove them. Exceptions: seed an initial list when the channel has no models, explicit user add/remove, and an explicit "keep in sync with upstream" opt-in.
- **Product constraint**: do not select-all and submit blindly — step 3 reports the "priced model count M"; converge to "selected N == priced M".

### 4.3 Step 3: Fetch Prices (Read-Only)

- **Two-source comparison**: official prices come from the global official-price priority chain (vendor site → Models.dev → LiteLLM → upstream-derived candidate); channel prices come from the upstream account quote. The two identities are strictly isolated and never backfill each other.
- **Unavailable reasons**: expired reference / awaiting verification / no reference source / upstream-expression-only, with the billing expression shown in a separate column. This is the product decision of "never promote an expression to an official price" — the expression is a billing contract, not a vendor list price.
- **Create endpoint**: `/api/channel/price-preview` takes the form's connection fields, reuses each provider's read-only fetcher, and writes no channel, price row, or version.
- **Edit endpoint**: `/api/channel/:id/price-preview` has the server resolve saved credentials by channelId to fetch live prices; the browser only gets a masked key and never sends credentials back; also writes nothing. This fixes the edit-mode limitation of seeing only a historical snapshot with no way to refresh official prices.
- **Uter.api**: a dedicated catalogue preview shows prices by current billing group, giving immediate visibility for newly selected models in edit mode.

### 4.4 Step 4: Configure Prices

- **Three decisions**: price basis (official / channel), basis price type (official price / upstream quote), pricing rule (fixed multiplier / discount-plus, etc.) plus value.
- **Explicit "Apply"**: entering a value is only a draft; only clicking "Apply" writes the `pricingSnapshot` into the submit pipeline. This prevents "filled but not saved, created with defaults".
- **Rule validity is decided by the backend**: dimension conflicts, multiplier ranges, `discount_plus` limits, and real tier conflicts are all adjudicated in Go; the frontend only applies interaction constraints.
- **Discount-plus exclusivity**: computed against both channel and official bases, mutually exclusive with the "current price" basis.

### 4.5 Step 5: Automatic Updates

- **Model-count strategy**: keep in sync with upstream / keep in sync with manual selection. Only the former is an explicit opt-in that allows automatic add/remove; the latter (default) holds the manual boundary.
- **Two independent intervals**: official-price refresh interval and channel-price refresh interval.
- **Explicit "Stage cadence"**: like step 4's Apply, an independent save action; tab switching does not lose it, but without staging it is not written.
- **Single rule source**: automatic pricing only reads the channel's `batch_pricing_config`; hidden schedule basis/mode/value do not participate; no valid rule or empty model list fails closed.

---

## 5. Channel-Type Differences (Product View)

| Dimension | Uter.api (64) | Uter Route (65) | Bailian | Generic built-in |
|---|---|---|---|---|
| Creation | Batch by credential slots (one row per group) | Single channel | Single channel | Single channel |
| Group field | Yes, required | No | No | No |
| Model catalogue | `/v1/models` + group-authorisation filtering | Pricing catalogue `/api/pricing` (authoritative) | Upstream catalogue + plugin-extension second-level select-all | Upstream catalogue |
| Model-count strategy | Keep in sync with upstream | Keep in sync (full accounting) | Keep in sync with manual selection | Per configuration |
| Price basis | Official price | Channel price | Channel price | Per configuration |
| Basis type | Official price | Upstream quote | Upstream quote | Per configuration |
| Special conversion | Historical `1 RMB = 1 USD` rule (this channel only, versioned) | None | RMB converted to USD by system rate | None |
| Publish gate | Unauthorised group models blocked | Empty selection forbidden; full in-sale model accounting | review-only rows must converge | Generic billability check |

---

## 6. Submit and Publish State Machine

### 6.1 Submit Pipeline (Create)

```
Provider selection → connection info
  → [submit] create/reuse draft (POST /channel/draft, idempotent)
  → sync upstream prices (provisionCreatedChannel)
  → write batch-pricing config (saveChannelBatchPricingConfig)
  → apply staged pricing (batchChannelModelPricing, dry_run=false)
  → write automatic-update schedule (setChannelPricingSchedule)
  → save console credentials (if any)
  → final save + publish (channelMutation → UpdateChannel / publish)
```

**Key product decisions**:
- The draft is created at final submit, not while the operator fills the form — a failed sync keeps the draft for retry.
- The idempotency key spans draft creation and final save: retries reuse the first attempt's result.
- Pricing rules, schedule, and console credentials are three independent save actions; any failure keeps the draft and does not publish a half-built channel.

### 6.2 Uter.api Batch-Creation Branch

Uter.api does not use the single-draft path; `createUterAPIChannels` creates channels batch-wise per credential slot: each slot (group + key + optional branding) produces one channel; empty slots or missing keys are blocked before submit and jump back to step 1. Branding is only sent when explicitly edited by the operator; otherwise each group keeps its built-in logo.

### 6.3 Publish Gates

`POST /channel/draft/:id/publish` decides in this order:

1. **Idempotency**: a repeated publish returns the same result without repeating side effects;
2. **Concurrency lock**: concurrent publishes of one channel return 409 rather than overwriting each other;
3. **Already published**: returns idempotent success and rebuilds abilities;
4. **Draft marker**: non-draft channels are rejected (`Only draft channels can be published`);
5. **Empty selection**: Uter Route with no selected models is rejected outright;
6. **Billable-price gate**: each selected model requires a unique, `configured`, versioned price row with a sale-price expression; otherwise `CHANNEL_DRAFT_PRICING_NOT_BILLABLE` is returned with model names and reasons (`PRICE_MISSING / SALE_PRICE_MISSING / PRICE_IDENTITY_AMBIGUOUS / PRICE_EXPRESSION_INVALID`).
7. **Publish success**: `status=1`, draft marker cleared, `pricing_mode=CHANNEL_SCOPED_ACTIVE`, abilities rebuilt one-for-one from selected models.

**HTTP 200 is not publish success**: gate failures are returned at the business layer as `success=false`; always read the response body.

### 6.4 Failure Recovery

- Sync failure: draft is kept, retry reuses the idempotency key;
- `PRICE_MISSING`: remove unauthorised models by the returned names, re-apply rules, republish; never hand-craft price rows;
- Uter.api validation failure at creation stops at `status=0 / CHANNEL_SCOPED_PENDING` with **no draft marker** — do not call publish; repair via batch pricing apply, which auto-activates on success (`activated=true`);
- Post-publish cache rebuild failure: recover via idempotent retry, never roll back the database version.

---

## 7. Data Contract and Identity Isolation

- **Official / channel / sale price identities are isolated**: official price comes from the independent official-reference chain, channel price is the upstream account quote, sale price is the rule calculation. They do not share one ambiguous `price` field and never backfill each other.
- **Billing expression is not an official price**: `billing_expr` is a billing contract, official Tiers are vendor list prices; expression coefficients must never be written into official Tiers.
- **Price-row uniqueness**: each selected model must have a unique configured price row; historical rows are retained and filtered by current model selection, never deleted for "sync".
- **Verification checklist**: after publishing require `status=1`, draft cleared, `pricing_mode=CHANNEL_SCOPED_ACTIVE`, and all selected models billable in the billing audit.

---

## 8. Product Boundaries and Prohibitions

1. Never echo or persist a real key in the browser; the mask is display-only.
2. Never auto-replace operator-entered icons, names, descriptions, or payment parameters.
3. Never rewrite a live channel with draft state: edit-mode price preview must be read-only.
4. Never fabricate price rows, relax assertions, or change business facts to pass a publish gate.
5. `status=3` (auto-disabled) is an operational state; scripts must not restore it automatically.
6. After creation, filter by name to confirm there are no duplicate same-named channels.

---

## 9. Relationship with Other Flows

- **Edit**: the same six-step wizard; read-only price preview uses the server endpoint keyed by channelId; no price sync before the operator presses Update.
- **Automatic updates**: the `batch_pricing_config` and schedule staged at creation are the sole rule source for later automatic refresh.
- **Monitoring**: validates only published, in-sale, price-valid models; it does not create or edit channels.
- **Pricing page**: consumes only backend-published price versions and rule results; never recalculates locally.
