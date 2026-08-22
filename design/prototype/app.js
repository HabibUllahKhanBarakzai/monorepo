const photos = {
  green: "https://images.unsplash.com/photo-1595777457583-95e059d581b8?auto=format&fit=crop&w=900&q=82",
  cream: "https://images.unsplash.com/photo-1566174053879-31528523f8ae?auto=format&fit=crop&w=900&q=82",
  pink: "https://images.unsplash.com/photo-1568252542512-9fe8fe9c87bb?auto=format&fit=crop&w=900&q=82",
  black: "https://images.unsplash.com/photo-1539109136881-3be0616acf4b?auto=format&fit=crop&w=900&q=82",
  blue: "https://images.unsplash.com/photo-1594633312681-425c7b97ccd1?auto=format&fit=crop&w=900&q=82",
  bag: "https://images.unsplash.com/photo-1584917865442-de89df76afd3?auto=format&fit=crop&w=900&q=82",
  heels: "https://images.unsplash.com/photo-1543163521-1bf539c55dd2?auto=format&fit=crop&w=900&q=82",
  shawl: "https://images.unsplash.com/photo-1609803384069-19f3e5a70e75?auto=format&fit=crop&w=900&q=82"
};

const products = [
  { image: photos.green, brand: "Maria B", name: "Crimson embroidered three-piece", price: "12,500", priceValue: 12500, city: "Lahore", condition: "Excellent", size: "M", category: "Formal wear", color: "Crimson" },
  { image: photos.cream, brand: "Sana Safinaz", name: "Ivory organza formal", price: "18,000", priceValue: 18000, city: "Karachi", condition: "Like new", size: "M", category: "Formal wear", color: "Ivory" },
  { image: photos.pink, brand: "Zara Shahjahan", name: "Rose lawn co-ord set", price: "8,750", priceValue: 8750, city: "Islamabad", condition: "Good", size: "S", category: "Eastern wear", color: "Rose" },
  { image: photos.black, brand: "Sapphire", name: "Black embroidered kurta", price: "5,200", priceValue: 5200, city: "Rawalpindi", condition: "Excellent", size: "L", category: "Kurtas", color: "Black" },
  { image: photos.blue, brand: "Khaadi", name: "Blue linen two-piece", price: "6,400", priceValue: 6400, city: "Lahore", condition: "Good", size: "M", category: "Eastern wear", color: "Blue" },
  { image: photos.bag, brand: "Coach", name: "Tabby shoulder bag", price: "42,000", priceValue: 42000, city: "Karachi", condition: "Like new", size: "One size", category: "Bags", color: "Red" },
  { image: photos.heels, brand: "Charles & Keith", name: "Nude slingback heels", price: "9,800", priceValue: 9800, city: "Islamabad", condition: "Excellent", size: "39", category: "Shoes", color: "Nude" },
  { image: photos.shawl, brand: "Unbranded", name: "Handwoven wool shawl", price: "7,500", priceValue: 7500, city: "Peshawar", condition: "Good", size: "One size", category: "Shawls", color: "Black" }
];

const state = {
  sellStep: 0,
  draft: { title: "Untitled listing", category: "—", condition: "—", price: "—", location: "—", photos: 0 },
  query: "",
  inventoryFilter: "All",
  authenticated: false,
  sellerEnabled: false,
  authIntent: "buy",
  authStep: "phone",
  returningAccount: false,
  sellerOnboardingStep: "kind",
  sellerKind: "solo",
  photoIntakeOpen: false,
  photoUrls: [],
  searchMode: "ai",
  aiQuery: "",
  aiInterpretation: null,
  aiCondition: "",
  catalogFilters: { category: [], size: [], condition: [], city: [], minPrice: "", maxPrice: "" },
  offerAmount: 11000,
  offerSent: false,
  offerCountered: false,
  disputeReason: "",
  evidenceAdded: false,
  rating: 5,
  fulfilmentMethod: "dropoff",
  payoutDocuments: 0
};

const app = document.querySelector("#app");
const routes = {
  home: renderHome,
  search: renderSearch,
  saved: renderSaved,
  listing: renderListing,
  sell: renderSell,
  inventory: renderInventory,
  messages: renderMessages,
  profile: renderProfile,
  "seller-messages": renderMessages,
  "seller-profile": renderProfile,
  orders: renderOrders,
  "order-detail": renderOrderDetail,
  tracking: renderTracking,
  purchases: renderPurchases,
  inspection: renderInspection,
  dispute: renderDispute,
  "dispute-status": renderDisputeStatus,
  review: renderReview,
  offer: renderOffer,
  fulfilment: renderFulfilment,
  "public-seller": renderPublicSeller,
  "listing-manage": renderListingManage,
  "payout-setup": renderPayoutSetup,
  payouts: renderPayouts,
  auth: renderAuth,
  "seller-onboarding": renderSellerOnboarding,
  checkout: renderCheckout,
  "payment-redirect": renderPaymentRedirect,
  "order-success": renderOrderSuccess
};

function icon(name) { return `<svg aria-hidden="true"><use href="#${name}"></use></svg>`; }

function productCard(product, index, saved = index < 2) {
  return `<article class="product-card" data-open-listing>
    <div class="product-media">
      <img src="${product.image}" alt="${product.name}" loading="lazy">
      <button class="save-button ${saved ? "saved" : ""}" data-save aria-label="${saved ? "Remove from saved" : "Save item"}">${icon("heart")}</button>
      <span class="condition-badge">${product.condition}</span>
    </div>
    <div class="product-info">
      <p class="product-brand">${product.brand}</p>
      <h3 class="product-name">${product.name}</h3>
      <div class="product-bottom"><strong class="price">PKR ${product.price}</strong><span class="location">${product.city}</span></div>
    </div>
  </article>`;
}

function renderHome() {
  app.innerHTML = `<div class="view">
    ${catalogNav()}
    <section class="market-hero">
      <div class="market-hero-copy">
        <p class="eyebrow">Your wardrobe has more to give</p>
        <h1>Sell it simply. Find it preloved.</h1>
        <p>Give great fashion another life. Browse freely, or let our listing assistant turn a few words and photos into a polished listing.</p>
        <button class="button primary" data-go="sell">Sell an item ${icon("arrow")}</button>
        <div class="trust-row"><span>${icon("shield")} Protected payments</span><span>${icon("map")} Delivery across Pakistan</span></div>
      </div>
      <div class="market-hero-media"><img src="${photos.green}" alt="A preloved crimson formal dress"></div>
    </section>
    <div class="page marketplace-page">
      <div class="public-intro"><div><h2>Recommended for you</h2><p>Fresh finds from wardrobes across Pakistan.</p></div><button class="text-link" data-go="search">See more →</button></div>
      <div class="product-grid">${products.slice(0, 8).map(productCard).join("")}</div>
      <div class="section-row"><div><h2 class="section-heading">Shop by category</h2><p class="section-copy">Go straight to what you love.</p></div></div>
      <div class="category-strip">
        ${[["✦","Eastern wear"],["◒","Western wear"],["◇","Bags"],["⌁","Shoes"],["◎","Jewellery"],["▱","Menswear"]].map(([i,n]) => `<button class="category" data-go="search"><span class="category-icon">${i}</span><span>${n}</span></button>`).join("")}
      </div>
      <div class="section-row"><div><h2 class="section-heading">Popular right now</h2><p class="section-copy">Common paths into the catalogue.</p></div></div>
      <div class="popular-grid"><div class="link-cloud"><h3>Popular categories</h3>${["Lawn suits","Formal wear","Handbags","Heels","Dupattas","Men’s kurtas"].map(x => `<button data-search-term="${x}">${x}</button>`).join("")}</div><div class="link-cloud"><h3>Popular brands</h3>${["Maria B","Sana Safinaz","Khaadi","Sapphire","Zara Shahjahan","Coach"].map(x => `<button data-search-term="${x}">${x}</button>`).join("")}</div></div>
      <footer class="public-footer"><span>© 2026 Preloved Pakistan</span><nav><a href="#home">How it works</a><a href="#home">Trust & safety</a><a href="#home">Help centre</a><a href="#home">Terms</a><a href="#home">Privacy</a></nav></footer>
    </div>
  </div>`;
  document.querySelectorAll("[data-search-term]").forEach(el => el.addEventListener("click", () => { state.searchMode = "catalog"; state.query = el.dataset.searchTerm; location.hash = "search"; }));
}

function catalogNav() {
  return `<nav class="catalog-nav" aria-label="Catalogue categories"><button data-go="search">Browse all</button><button data-go="search">Women</button><button data-go="search">Eastern wear</button><button data-go="search">Men</button><button data-go="search">Designer</button><button data-go="search">Bags</button><button data-go="search">Shoes</button><button data-go="search">Jewellery</button></nav>`;
}

function renderSearch() {
  const isAI = state.searchMode === "ai";
  const shown = isAI ? (state.aiInterpretation ? rankedAIResults(state.aiInterpretation) : products) : catalogueResults(state.query);
  const value = isAI ? state.aiQuery : state.query;
  const modeSwitch = `<div class="search-mode-switch" role="tablist"><button class="ai-mode ${isAI ? "active" : ""}" data-search-mode="ai" role="tab">${icon("sparkles")} Ask AI</button><button class="${isAI ? "" : "active"}" data-search-mode="catalog" role="tab">${icon("sliders")} Use filters</button></div>`;
  const aiHeader = `<div style="display:flex;justify-content:flex-end">${modeSwitch}</div><section class="ai-search-intro"><span class="ai-mark">${icon("sparkles")}</span><h1>What are you looking for?</h1><p>Describe the piece, occasion, budget, size, colour, city—or even the feeling you want. I’ll turn it into a catalogue search you can inspect and change.</p></section><form class="ai-prompt-card" id="buyer-search-form"><span class="prompt-icon">${icon("sparkles")}</span><textarea id="search-input" rows="2" placeholder="Try: I need a medium formal under 20k for a mehndi in Lahore">${escapeHTML(value)}</textarea><button class="button primary" type="submit">${icon("arrow")}<span>Find pieces</span></button></form><div class="ai-prompt-meta"><span>${icon("check")} You’ll always see what AI understood</span><span>English, Urdu, and Roman Urdu supported in the planned experience</span></div>${state.aiInterpretation ? aiSearchSummary(state.aiInterpretation) : aiSearchStarters()}`;
  const catalogHeader = `<header class="buyer-search-head"><div><p class="eyebrow">Buyer catalogue</p><h1 class="page-title">Search every listing</h1><p class="page-copy">Combine keywords with exact catalogue filters.</p></div>${modeSwitch}</header><form class="search-command" id="buyer-search-form">${icon("search-icon")}<input id="search-input" value="${escapeHTML(value)}" placeholder="Search by item, brand, colour or city" autocomplete="off"><button class="button primary" type="submit">${icon("search-icon")}<span>Search</span></button></form>`;
  app.innerHTML = `<div class="view">${catalogNav()}<div class="page marketplace-page">
    ${isAI ? aiHeader : catalogHeader}
    ${!isAI ? `<div class="filter-bar search-mobile-filters"><button class="filter selected">${icon("sliders")} Filters</button><button class="filter">Size⌄</button><button class="filter">Price⌄</button><button class="filter">City⌄</button></div>` : ""}
    ${isAI && !state.aiInterpretation ? `<div class="ai-browse-divider">Or browse fresh listings</div>` : ""}
    <div class="search-layout ${isAI ? "ai-results-layout" : ""}">${isAI ? "" : `<aside class="filter-panel">${searchFilters()}</aside>`}<section class="result-area"><div class="results-head"><div><strong>${isAI ? state.aiInterpretation ? "Best matches for your request" : "Fresh listings" : state.query ? `Results for “${state.query}”` : "All listings"}</strong><span> · ${shown.length} items</span></div><button class="results-sort">${isAI && state.aiInterpretation ? "Best match" : "Newest first"}⌄</button></div>${shown.length ? `<div class="product-grid" id="search-results">${shown.map(productCard).join("")}</div>` : `<div class="search-empty">No close matches yet.<br>Try making the request broader or changing one detail.</div>`}</section></div>
  </div></div>`;
  bindSearch();
}

function aiSearchStarters() {
  const starters = [
    ["sparkles", "Shop for an occasion", "A medium formal under 20k for a mehndi in Lahore"],
    ["search-icon", "Find something specific", "Black embroidered kurta under 8k"],
    ["heart", "Roman Urdu mein poochain", "Shaadi ka medium jora 20 hazar se kam Lahore mein"]
  ];
  return `<section class="ai-starters"><p>Or start with an idea</p><div class="ai-starter-grid">${starters.map(([iconName,title,example])=>`<button class="ai-starter" data-ai-example="${example}">${icon(iconName)}<span><strong>${title}</strong><small>${example}</small></span></button>`).join("")}</div></section>`;
}

function escapeHTML(value) {
  return String(value).replaceAll("&", "&amp;").replaceAll('"', "&quot;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
}

function catalogueResults(query) {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  const filters = state.catalogFilters;
  return products.filter(product => {
    const text = `${product.brand} ${product.name} ${product.city} ${product.condition} ${product.category} ${product.color} ${product.size}`.toLowerCase();
    if (!words.every(word => text.includes(word))) return false;
    if (filters.category.length && !filters.category.includes(product.category)) return false;
    if (filters.size.length && !filters.size.includes(product.size)) return false;
    if (filters.condition.length && !filters.condition.includes(product.condition)) return false;
    if (filters.city.length && !filters.city.includes(product.city)) return false;
    if (filters.minPrice && product.priceValue < Number(filters.minPrice)) return false;
    if (filters.maxPrice && product.priceValue > Number(filters.maxPrice)) return false;
    return true;
  });
}

function interpretSearch(query) {
  const lower = query.toLowerCase();
  const cities = ["Lahore", "Karachi", "Islamabad", "Rawalpindi", "Peshawar"];
  const city = cities.find(item => lower.includes(item.toLowerCase()));
  const sizeMatch = lower.match(/\b(?:size\s*)?(xs|s|small|m|medium|l|large|xl)\b/i);
  const priceMatch = lower.match(/(?:under|below|less than|max(?:imum)?|se kam)[^0-9]*(\d+(?:\.\d+)?)\s*(k|hazar|hazaar)?/i) || lower.match(/(\d+(?:\.\d+)?)\s*(k|hazar|hazaar)?\s*(?:se kam|tak)/i);
  const category = /formal|wedding|shaadi|shadi|jora|joda/.test(lower) ? "Formal wear" : /kurta|kameez/.test(lower) ? "Kurtas" : /bag|handbag/.test(lower) ? "Bags" : /shoe|heel|jooti/.test(lower) ? "Shoes" : /shawl|chadar/.test(lower) ? "Shawls" : null;
  const colors = ["Black", "Blue", "Crimson", "Red", "Rose", "Ivory", "Nude"];
  const romanColors = { kala: "Black", kaala: "Black", neela: "Blue", neeli: "Blue", laal: "Red", surkh: "Crimson", gulabi: "Rose" };
  const color = colors.find(item => lower.includes(item.toLowerCase())) || Object.entries(romanColors).find(([term]) => lower.includes(term))?.[1];
  return { query, city, size: sizeMatch ? normalizeSize(sizeMatch[1]) : null, maxPrice: priceMatch ? Math.round(Number(priceMatch[1]) * (priceMatch[2] ? 1000 : 1)) : null, category, color };
}

function normalizeSize(value) {
  return ({ small: "S", medium: "M", large: "L" })[value.toLowerCase()] || value.toUpperCase();
}

function rankedAIResults(filters) {
  return products.map(product => {
    let score = 0;
    if (filters.city && product.city === filters.city) score += 3;
    if (filters.size && product.size === filters.size) score += 3;
    if (filters.maxPrice && product.priceValue <= filters.maxPrice) score += 3;
    if (filters.category && product.category === filters.category) score += 3;
    if (filters.color && product.color === filters.color) score += 2;
    if (state.aiCondition && product.condition === state.aiCondition) score += 2;
    return { product, score };
  }).filter(item => item.score > 0).sort((a,b)=>b.score-a.score || a.product.priceValue-b.product.priceValue).map(item=>item.product);
}

function aiSearchSummary(filters) {
  const chips = [filters.category, filters.size && `Size ${filters.size}`, filters.maxPrice && `Up to PKR ${filters.maxPrice.toLocaleString("en-PK")}`, filters.city, filters.color].filter(Boolean);
  const count = rankedAIResults(filters).length;
  return `<section class="ai-search-panel complete"><div class="ai-search-top"><span class="ai-mark">${icon("check")}</span><div><strong>I found ${count} promising ${count === 1 ? "match" : "matches"}</strong><p>These are ranked by your priorities. Close alternatives stay visible when they satisfy most—not all—of the request.</p></div><button class="text-link" data-edit-ai>Change request</button></div><div class="ai-filter-chips">${chips.map(chip=>`<span class="ai-filter-chip">${icon("check")}${chip}</span>`).join("")}</div><div class="ai-question"><span>One quick refinement: how flexible are you on condition?</span><div class="ai-question-options"><button class="${state.aiCondition === "Excellent" ? "selected" : ""}" data-ai-condition="Excellent">Excellent only</button><button class="${state.aiCondition === "" ? "selected" : ""}" data-ai-condition="">Any condition</button></div></div></section>`;
}

function searchFilters() {
  const filters = state.catalogFilters;
  const options = (type, values) => values.map(value => { const label=Array.isArray(value)?value[0]:value; const count=Array.isArray(value)?value[1]:null; return `<label class="filter-option"><input type="checkbox" data-catalog-filter="${type}" value="${label}" ${filters[type].includes(label)?"checked":""}><span>${label}</span>${count?`<span>${count}</span>`:""}</label>`; }).join("");
  return `<div class="filter-panel-head"><strong>Filters</strong><button class="text-link" data-clear-filters>Clear</button></div><section class="filter-section"><h3>Category</h3><div class="filter-options">${options("category",[["Eastern wear",42],["Formal wear",18],["Kurtas",31],["Bags",24],["Shoes",19]])}</div></section><section class="filter-section"><h3>Size</h3><div class="filter-options">${options("size",["XS","S","M","L","XL","One size"])}</div></section><section class="filter-section"><h3>Price (PKR)</h3><div class="price-fields"><input data-price-filter="minPrice" inputmode="numeric" value="${filters.minPrice}" placeholder="Min"><input data-price-filter="maxPrice" inputmode="numeric" value="${filters.maxPrice}" placeholder="Max"></div></section><section class="filter-section"><h3>Condition</h3><div class="filter-options">${options("condition",["Like new","Excellent","Good"])}</div></section><section class="filter-section"><h3>Location</h3><div class="filter-options">${options("city",["Lahore","Karachi","Islamabad","Rawalpindi"])}</div></section>`;
}

function bindSearch() {
  document.querySelectorAll("[data-search-mode]").forEach(button=>button.addEventListener("click",()=>{ state.searchMode=button.dataset.searchMode; renderSearch(); }));
  document.querySelector("#buyer-search-form")?.addEventListener("submit", event => { event.preventDefault(); const input=document.querySelector("#search-input").value.trim(); if(state.searchMode === "ai") { state.aiQuery=input; state.aiInterpretation=interpretSearch(input); } else state.query=input; renderSearch(); });
  document.querySelector("#search-input")?.addEventListener("keydown", event => { if(state.searchMode === "ai" && event.key === "Enter" && !event.shiftKey) { event.preventDefault(); document.querySelector("#buyer-search-form")?.requestSubmit(); } });
  document.querySelectorAll("[data-ai-example]").forEach(button=>button.addEventListener("click",()=>{ state.aiQuery=button.dataset.aiExample; state.aiInterpretation=interpretSearch(state.aiQuery); renderSearch(); }));
  document.querySelectorAll("[data-ai-condition]").forEach(button=>button.addEventListener("click",()=>{ state.aiCondition=button.dataset.aiCondition; renderSearch(); }));
  document.querySelector("[data-edit-ai]")?.addEventListener("click",()=>document.querySelector("#search-input")?.focus());
  document.querySelectorAll("[data-catalog-filter]").forEach(input=>input.addEventListener("change",()=>{ const type=input.dataset.catalogFilter; state.catalogFilters[type]=input.checked?[...state.catalogFilters[type],input.value]:state.catalogFilters[type].filter(value=>value!==input.value); renderSearch(); }));
  document.querySelectorAll("[data-price-filter]").forEach(input=>input.addEventListener("change",()=>{ state.catalogFilters[input.dataset.priceFilter]=input.value.replace(/\D/g,""); renderSearch(); }));
  document.querySelector("[data-clear-filters]")?.addEventListener("click",()=>{ state.catalogFilters={category:[],size:[],condition:[],city:[],minPrice:"",maxPrice:""}; renderSearch(); });
}

function renderSaved() {
  app.innerHTML = `<div class="view page">
    <div><p class="eyebrow">Your shortlist</p><h1 class="page-title">Saved items</h1><p class="page-copy">Pieces you liked, together in one quiet place.</p></div>
    <div class="section-row"><h2 class="section-heading">6 saved</h2><button class="text-link">Recently saved⌄</button></div>
    <div class="product-grid">${products.slice(0, 6).map((p,i) => productCard(p,i,true)).join("")}</div>
  </div>`;
}

function renderListing() {
  const p = products[0];
  app.innerHTML = `<div class="view">${catalogNav()}<div class="page marketplace-page">
    <a class="back-link" href="#home">${icon("arrow-left")} Back to discovery</a>
    <div class="detail-layout">
      <div class="gallery"><img src="${p.image}" alt="Crimson embroidered suit"><img src="${photos.cream}" alt="Fabric detail"><img src="${photos.shawl}" alt="Embroidered detail"></div>
      <section class="detail-panel">
        <p class="eyebrow">${p.brand} · Excellent condition</p><h1 class="page-title">${p.name}</h1><p class="detail-price">PKR ${p.price}</p>
        <div class="detail-meta"><div class="meta-item"><small>Size</small><strong>Medium</strong></div><div class="meta-item"><small>Ships from</small><strong>Lahore</strong></div><div class="meta-item"><small>Category</small><strong>Eastern wear</strong></div><div class="meta-item"><small>Included</small><strong>3 pieces</strong></div></div>
        <div class="section-row"><h2 class="section-heading">About this piece</h2></div><p class="description">Crimson embroidered three-piece by Maria B. Worn twice and professionally dry-cleaned. Includes the shirt, matching trousers and chiffon dupatta. No stains, tears or alterations.</p>
        <a class="seller-card" href="#public-seller"><span class="avatar">SA</span><span><strong>Sarah Ahmed</strong><small>@sarahscloset · 18 sales · Lahore</small></span><span class="status live">View profile</span></a>
        <div class="purchase-actions" style="grid-template-columns:1fr 1fr auto"><button class="button primary" data-buy>Buy now</button><button class="button secondary" data-offer>Make an offer</button><button class="button secondary" data-toast="Item saved">${icon("heart")}</button></div>
        <p class="section-copy" style="text-align:center;margin-top:10px">Your payment is held safely until delivery.</p>
      </section>
    </div>
  </div></div>`;
}

function intentSummary() {
  if (state.authIntent === "sell") return `<div class="intent-summary"><span class="ai-mark">${icon("sparkles")}</span><span><strong>Continue to sell an item</strong><small>Your description will start after account setup.</small></span></div>`;
  return `<div class="intent-summary"><img src="${photos.green}" alt=""><span><strong>${state.authIntent === "offer" ? "Make an offer on" : "Continue buying"}</strong><small>Maria B crimson three-piece · PKR 12,500</small></span></div>`;
}

function authHeading() {
  if (state.authIntent === "sell") return "Start selling on Preloved";
  if (state.authIntent === "offer") return "Sign in to make an offer";
  return "Sign in to continue";
}

function renderAuth() {
  const progress = state.authStep === "phone" ? 33 : state.authStep === "otp" ? 66 : 100;
  let content;
  if (state.authStep === "phone") {
    content = `${intentSummary()}<p class="eyebrow">One account for buying and selling</p><h1>${authHeading()}</h1><p class="auth-card-copy">Enter your Pakistani mobile number. If an account already exists, we’ll sign you in—there is no separate login form.</p><form class="form-stack" data-phone-form><div class="field-group"><label for="auth-phone">Mobile number</label><input class="text-field mono" id="auth-phone" type="tel" inputmode="tel" placeholder="0300 1234567" value="${state.returningAccount ? "0300 1234567" : ""}" required><span class="field-hint">0300, +92 and 0092 formats all work.</span></div><button class="button primary" type="submit">Send code</button></form><p class="form-footnote">${state.returningAccount ? "Demoing a returning account. " : "Already have an account? "}<button data-returning>${state.returningAccount ? "Use a new number" : "Use existing account demo"}</button></p>`;
  } else if (state.authStep === "otp") {
    content = `${intentSummary()}<button class="auth-back" data-auth-back>${icon("arrow-left")} Change number</button><p class="eyebrow">Phone verification</p><h1>Enter the six-digit code</h1><p class="auth-card-copy">We sent it to <span class="mono">+92 300 •••• 567</span>. It expires in five minutes.</p><form class="form-stack" data-otp-form><div class="otp-row">${Array.from({length:6},(_,i)=>`<input aria-label="Digit ${i+1}" inputmode="numeric" maxlength="1" value="${i+1}">`).join("")}</div><button class="button primary" type="submit">Continue</button></form><p class="form-footnote">Didn’t get it? <button data-toast="A fresh code was sent">Send another code</button></p>`;
  } else {
    content = `${intentSummary()}<p class="eyebrow">Last account step</p><h1>Choose how you’ll appear</h1><p class="auth-card-copy">Buyers and sellers only see your handle. We never show your real name or delivery address to another member.</p><form class="form-stack" data-handle-form><div class="field-group"><label for="auth-handle">Handle</label><div class="prefix-field"><span>@</span><input class="text-field" id="auth-handle" value="habib.k" placeholder="sana.k" required></div><span class="field-hint">Letters, numbers, dots and underscores.</span></div><fieldset style="border:0;padding:0;margin:0"><legend class="field-label" style="margin-bottom:7px">Language</legend><div class="language-options"><label class="choice-tile selected"><input type="radio" name="language" checked><span><strong>English</strong><small>Continue in English</small></span></label><label class="choice-tile"><input type="radio" name="language"><span><strong>اردو</strong><small>Urdu</small></span></label></div></fieldset><div class="privacy-note">${icon("shield")}<span>Your phone, real name and address stay private. Couriers receive only what they need for delivery.</span></div><button class="button primary" type="submit">Create account</button></form>`;
  }
  app.innerHTML = `<div class="view auth-shell"><div class="auth-brand"><a class="wordmark" href="#home"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4 16V5.5A1.5 1.5 0 0 1 5.5 4H10a4 4 0 0 1 0 8H7"/></svg><span>Preloved</span></a></div><section class="auth-card"><div class="auth-progress"><span style="width:${progress}%"></span></div><div class="auth-card-body">${content}</div></section></div>`;
  bindAuth();
}

function bindAuth() {
  document.querySelector("[data-phone-form]")?.addEventListener("submit", event => { event.preventDefault(); state.authStep = "otp"; renderAuth(); });
  document.querySelector("[data-returning]")?.addEventListener("click", () => { state.returningAccount = !state.returningAccount; renderAuth(); });
  document.querySelector("[data-auth-back]")?.addEventListener("click", () => { state.authStep = "phone"; renderAuth(); });
  document.querySelector("[data-otp-form]")?.addEventListener("submit", event => { event.preventDefault(); if (state.returningAccount) finishAuthentication(); else { state.authStep = "handle"; renderAuth(); } });
  document.querySelector("[data-handle-form]")?.addEventListener("submit", event => { event.preventDefault(); finishAuthentication(); });
  const digits = [...document.querySelectorAll(".otp-row input")];
  digits.forEach((input,index) => input.addEventListener("input", () => digits[index+1]?.focus()));
  bindPageEvents();
}

function beginAuthentication(intent) {
  state.authIntent = intent;
  state.authStep = "phone";
  state.returningAccount = false;
  location.hash = "auth";
}

function finishAuthentication() {
  state.authenticated = true;
  if (state.authIntent === "sell" && !state.sellerEnabled) location.hash = "seller-onboarding";
  else if (state.authIntent === "buy") location.hash = "checkout";
  else location.hash = "offer";
}

function renderSellerOnboarding() {
  const choosing = state.sellerOnboardingStep === "kind";
  const content = choosing
    ? `<p class="eyebrow">Selling is an account capability</p><h1>How do you want to sell?</h1><p class="auth-card-copy">This stays the same account you use to buy. You can change the selling setup later.</p><div class="seller-kind-grid"><button class="choice-tile ${state.sellerKind === "solo" ? "selected" : ""}" data-kind="solo"><span><strong>My own wardrobe</strong><small>Occasional one-of-one pieces</small></span></button><button class="choice-tile ${state.sellerKind === "boutique" ? "selected" : ""}" data-kind="boutique"><span><strong>A boutique</strong><small>Storefront, catalogue and inventory</small></span></button></div><button class="button primary" style="width:100%;margin-top:16px" data-seller-next>Continue</button><p class="form-footnote">No CNIC or payout details yet. We ask after your first sale.</p>`
    : `<button class="auth-back" data-seller-back>${icon("arrow-left")} Seller type</button><p class="eyebrow">Seller setup · ${state.sellerKind === "solo" ? "Personal wardrobe" : "Boutique"}</p><h1>Set up selling</h1><p class="auth-card-copy">We only need your shipping city and three clear marketplace agreements.</p><form class="form-stack" data-seller-form>${state.sellerKind === "boutique" ? `<div class="field-group"><label>Storefront name</label><input class="text-field" value="Habib’s wardrobe" required></div>` : ""}<div class="field-group"><label for="seller-city">Where you ship from</label><select class="select-field" id="seller-city"><option>Lahore</option><option>Karachi</option><option>Islamabad</option><option>Rawalpindi</option><option>Peshawar</option></select></div><div class="check-list"><label class="term-row"><input type="checkbox" checked><span><strong>Replica policy</strong><small>I’ll label replicas and never misrepresent authenticity.</small></span></label><label class="term-row"><input type="checkbox" checked><span><strong>Condition disclosure</strong><small>I’ll show and describe flaws clearly.</small></span></label><label class="term-row"><input type="checkbox" checked><span><strong>Stay on-platform</strong><small>Negotiation and payment remain inside Preloved.</small></span></label></div><button class="button primary" type="submit">Start selling</button></form>`;
  app.innerHTML = `<div class="view auth-shell"><div class="auth-brand"><a class="wordmark" href="#home"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4 16V5.5A1.5 1.5 0 0 1 5.5 4H10a4 4 0 0 1 0 8H7"/></svg><span>Preloved</span></a></div><section class="auth-card wide"><div class="auth-progress"><span style="width:${choosing ? 50 : 100}%"></span></div><div class="auth-card-body">${content}</div></section></div>`;
  document.querySelectorAll("[data-kind]").forEach(el => el.addEventListener("click", () => { state.sellerKind = el.dataset.kind; renderSellerOnboarding(); }));
  document.querySelector("[data-seller-next]")?.addEventListener("click", () => { state.sellerOnboardingStep = "details"; renderSellerOnboarding(); });
  document.querySelector("[data-seller-back]")?.addEventListener("click", () => { state.sellerOnboardingStep = "kind"; renderSellerOnboarding(); });
  document.querySelector("[data-seller-form]")?.addEventListener("submit", event => { event.preventDefault(); state.sellerEnabled = true; location.hash = "sell"; setTimeout(() => showToast("Selling is ready — describe your first item"), 80); });
}

function renderCheckout() {
  const protectionFee = Math.round(12500 * .05) + 50;
  app.innerHTML = `<div class="view checkout-shell">
    <header class="checkout-top">
      <a class="wordmark" href="#home"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4 16V5.5A1.5 1.5 0 0 1 5.5 4H10a4 4 0 0 1 0 8H7"/></svg><span>Preloved</span></a>
      <div class="checkout-progress" aria-label="Checkout progress"><span class="active">Details</span><i></i><span>Payment</span><i></i><span>Confirmed</span></div>
      <span class="checkout-safe">${icon("shield")} Secure checkout</span>
    </header>
    <main class="checkout-frame">
      <a class="checkout-back" href="#listing">${icon("arrow-left")} Back to item</a>
      <div class="checkout-title"><div><p class="eyebrow">Protected purchase</p><h1>Complete your order</h1><p>One-of-one item. It becomes yours after payment is confirmed.</p></div><span class="checkout-reservation">${icon("clock")} Not reserved yet</span></div>
      <div class="checkout-layout">
        <form class="checkout-main" id="checkout-form">
          <section class="checkout-section">
            <div class="checkout-section-head"><span class="step-number">1</span><div><h2>Where should we deliver?</h2><p>Used by the courier only. The seller never sees this address.</p></div><span class="section-status">Required</span></div>
            <div class="checkout-address-banner">${icon("map")}<span><strong>Delivering within Pakistan</strong><small>Courier coverage and timing are confirmed before payment.</small></span></div>
            <div class="form-grid">
              <div class="field-group"><label for="checkout-first-name">First name</label><input id="checkout-first-name" class="text-field" value="Habib" autocomplete="given-name" required></div>
              <div class="field-group"><label for="checkout-last-name">Last name</label><input id="checkout-last-name" class="text-field" value="Khan" autocomplete="family-name" required></div>
              <div class="field-group wide"><label for="checkout-address">House, street and area</label><input id="checkout-address" class="text-field" placeholder="e.g. House 18, Street 4, Gulberg III" autocomplete="street-address" required></div>
              <div class="field-group"><label for="checkout-city">City</label><select id="checkout-city" class="select-field" autocomplete="address-level2"><option>Lahore</option><option>Karachi</option><option>Islamabad</option><option>Rawalpindi</option><option>Peshawar</option></select></div>
              <div class="field-group"><label for="checkout-landmark">Nearby landmark <span>Optional</span></label><input id="checkout-landmark" class="text-field" placeholder="Helps the courier find you"></div>
              <div class="field-group wide"><label for="checkout-phone">Phone for courier</label><div class="checkout-phone"><span>+92</span><input id="checkout-phone" class="text-field mono" value="300 1234567" inputmode="tel" autocomplete="tel" required></div></div>
            </div>
          </section>
          <section class="checkout-section">
            <div class="checkout-section-head"><span class="step-number">2</span><div><h2>Choose delivery</h2><p>We select a tracked courier based on both cities.</p></div></div>
            <div class="checkout-option-list">
              <label class="checkout-option selected"><input type="radio" name="delivery" value="standard" data-delivery-cost="250" checked><span class="option-radio"></span><span class="option-copy"><strong>Home delivery</strong><small>Tracked · estimated 3–5 working days</small></span><span class="option-price">PKR 250</span></label>
              <label class="checkout-option"><input type="radio" name="delivery" value="pickup" data-delivery-cost="180"><span class="option-radio"></span><span class="option-copy"><strong>Courier pickup point</strong><small>Choose the nearest point after payment · 3–6 days</small></span><span class="option-price">PKR 180</span></label>
            </div>
            <div class="checkout-courier-note">${icon("check")} Tracking and a four-digit delivery code will appear in your order.</div>
          </section>
          <section class="checkout-section">
            <div class="checkout-section-head"><span class="step-number">3</span><div><h2>How would you like to pay?</h2><p>Prepaid orders receive full payment protection.</p></div></div>
            <div class="payment-methods">
              <label class="payment-method selected"><input type="radio" name="payment" value="card" checked><span class="payment-icon">••••</span><span><strong>Debit or credit card</strong><small>Visa · Mastercard</small></span><span class="option-radio"></span></label>
              <label class="payment-method"><input type="radio" name="payment" value="wallet"><span class="payment-icon">PK</span><span><strong>Mobile wallet</strong><small>JazzCash · Easypaisa</small></span><span class="option-radio"></span></label>
              <div class="payment-method locked" aria-disabled="true"><span class="payment-icon">COD</span><span><strong>Cash on delivery</strong><small>Unlocks after one successful prepaid order</small></span><span class="lock-pill">Locked</span></div>
            </div>
            <div class="payment-detail payment-handoff" data-payment-detail="card">
              <span class="handoff-icon">${icon("shield")}</span><span><strong>Card details stay with the payment provider</strong><small>After reviewing this order, you’ll continue to our licensed partner’s secure page to enter your card. Preloved never receives or stores your card number or security code.</small></span>
            </div>
            <div class="payment-detail payment-handoff" data-payment-detail="wallet" hidden>
              <span class="handoff-icon">PK</span><span><strong>Choose your wallet on the provider page</strong><small>You’ll select JazzCash or Easypaisa and authorize payment with the provider. Preloved never asks for your wallet PIN.</small></span>
            </div>
            <details class="cod-explainer"><summary>Why is cash on delivery locked?</summary><p>COD creates a high return risk for one-of-one items. It unlocks after one completed prepaid order, then requires the shipping fee in advance. This protects sellers without removing COD permanently.</p></details>
          </section>
        </form>
        <aside class="order-summary">
          <div class="summary-heading"><span>Order summary</span><a href="#listing">Edit</a></div>
          <div class="order-item"><img src="${photos.green}" alt="Crimson Maria B three-piece"><span><strong>Maria B crimson three-piece</strong><small>Medium · Excellent</small><small>Sold by @sarahscloset</small></span><strong>PKR 12,500</strong></div>
          <div class="order-lines"><div class="order-line"><span>Item</span><span>PKR 12,500</span></div><div class="order-line"><span>Delivery</span><span data-delivery-price>PKR 250</span></div><div class="order-line"><span>Buyer protection <button type="button" data-toast="5% of item price + PKR 50">ⓘ</button></span><span>PKR ${protectionFee.toLocaleString("en-PK")}</span></div><div class="order-line total"><span>Total</span><span data-order-total>PKR 13,425</span></div></div>
          <div class="buyer-protection">${icon("shield")}<span><strong>Your payment stays protected</strong><small>Funds are held by our licensed payment partner. The seller is paid after delivery and your 48-hour inspection window.</small></span></div>
          <ul class="protection-list"><li>${icon("check")} Full refund if it never arrives</li><li>${icon("check")} Covered if materially not as described</li><li>${icon("check")} Seller never sees your payment details</li></ul>
          <button class="button primary checkout-pay" type="submit" form="checkout-form" data-pay-button>Continue to secure payment</button>
          <p class="checkout-consent" data-checkout-consent>You’ll authorize PKR 13,425 on the provider’s hosted page. Returning to Preloved does not mark an unpaid order as paid.</p>
        </aside>
      </div>
    </main>
  </div>`;

  const updateChoice = (selector, input) => {
    document.querySelectorAll(selector).forEach(option => option.classList.toggle("selected", option.contains(input)));
  };
  const updateTotal = () => {
    const selected = document.querySelector('input[name="delivery"]:checked');
    const delivery = Number(selected?.dataset.deliveryCost || 250);
    const total = 12500 + protectionFee + delivery;
    document.querySelectorAll("[data-delivery-price]").forEach(el => el.textContent = `PKR ${delivery.toLocaleString("en-PK")}`);
    document.querySelectorAll("[data-order-total]").forEach(el => el.textContent = `PKR ${total.toLocaleString("en-PK")}`);
    const consent = document.querySelector("[data-checkout-consent]");
    if (consent) consent.textContent = `You’ll authorize PKR ${total.toLocaleString("en-PK")} on the provider’s hosted page. Returning to Preloved does not mark an unpaid order as paid.`;
  };
  document.querySelectorAll('input[name="delivery"]').forEach(input => input.addEventListener("change", () => { updateChoice(".checkout-option", input); updateTotal(); }));
  document.querySelectorAll('input[name="payment"]').forEach(input => input.addEventListener("change", () => {
    updateChoice(".payment-method", input);
    document.querySelectorAll("[data-payment-detail]").forEach(panel => panel.hidden = panel.dataset.paymentDetail !== input.value);
  }));
  document.querySelector("#checkout-form")?.addEventListener("submit", event => {
    event.preventDefault();
    state.checkoutPayment = document.querySelector('input[name="payment"]:checked')?.value || "card";
    const button = document.querySelector("[data-pay-button]");
    if (button) { button.disabled = true; button.innerHTML = `${icon("clock")} Preparing secure handoff…`; }
    setTimeout(() => { location.hash = "payment-redirect"; }, 650);
  });
}

function renderPaymentRedirect() {
  const isWallet = state.checkoutPayment === "wallet";
  const method = isWallet ? "mobile wallet" : "card";
  app.innerHTML = `<div class="view payment-redirect-shell">
    <header class="payment-redirect-top"><a class="wordmark" href="#home"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4 16V5.5A1.5 1.5 0 0 1 5.5 4H10a4 4 0 0 1 0 8H7"/></svg><span>Preloved</span></a><span>${icon("shield")} Secure handoff</span></header>
    <main class="payment-redirect-card">
      <span class="redirect-provider-mark">${icon("send")}</span>
      <p class="eyebrow">Leaving Preloved</p>
      <h1>Continue with our payment partner</h1>
      <p>You’ll enter your ${method} details on the provider’s hosted, secure page. Your order stays unpaid until the provider confirms the payment to Preloved.</p>
      <div class="redirect-order"><span><small>Order PL-1048</small><strong>Maria B crimson three-piece</strong></span><strong>PKR 13,425</strong></div>
      <div class="redirect-status"><span></span><strong>Payment status</strong><em>Not paid yet</em></div>
      <ul class="redirect-boundary"><li>${icon("check")} Payment details are entered only with the provider</li><li>${icon("check")} A verified provider notification confirms payment</li><li>${icon("check")} Closing the provider page leaves this order unpaid</li></ul>
      <button class="button primary" data-provider-continue>Continue to secure provider</button>
      <button class="button ghost" data-go="checkout">Cancel and return to checkout</button>
      <p class="prototype-payment-note">Prototype simulation: the next click represents provider authorization and a verified payment callback.</p>
    </main>
  </div>`;
  document.querySelector("[data-provider-continue]")?.addEventListener("click", event => {
    const button = event.currentTarget;
    button.disabled = true;
    button.innerHTML = `${icon("clock")} Waiting for provider confirmation…`;
    setTimeout(() => { location.hash = "order-success"; }, 850);
  });
}

function renderOrderSuccess() {
  app.innerHTML = `<div class="view auth-shell"><div class="auth-brand"><a class="wordmark" href="#home"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4 16V5.5A1.5 1.5 0 0 1 5.5 4H10a4 4 0 0 1 0 8H7"/></svg><span>Preloved</span></a></div><section class="success-card"><span class="success-icon">${icon("check")}</span><p class="eyebrow">Order PL-1048</p><h1>Your order is confirmed</h1><p>Sarah has been notified and will ship your item. Your payment remains protected until delivery.</p><button class="button primary" data-go="tracking">Track delivery</button><button class="button secondary" data-go="messages">View conversation</button><button class="button ghost" data-go="home">Keep browsing</button></section></div>`;
}

function sellMessages() {
  const messages = [
    { ai: true, text: `<strong>Let’s create your listing.</strong><br>Describe the item naturally — include whatever you know about the brand, size, condition, price and location. You can add photos too.` }
  ];
  if (state.photoUrls.length && state.sellStep === 0) {
    messages.push({ ai: false, text: `<div class="photo-message-grid">${state.photoUrls.map((url,index)=>`<img src="${url}" alt="Uploaded item photo ${index+1}">`).join("")}</div>` });
    messages.push({ ai: true, text: `<strong>${state.photoUrls.length} photos added.</strong><br>Great start. Now tell me what the item is, its condition, and roughly what you want for it. I’ll ask only for anything still missing.` });
  }
  if (state.sellStep >= 1) messages.push({ ai: false, text: "Maria B crimson stitched three-piece suit. Medium, worn twice, no damage. Selling for 12,500 in Lahore." });
  if (state.sellStep >= 1) messages.push({ ai: true, text: `I’ve captured most of it. <strong>Does it include all three pieces, and has it been altered?</strong>` });
  if (state.sellStep >= 2) messages.push({ ai: false, text: "Yes, shirt, trousers and dupatta. No alterations." });
  if (state.sellStep >= 2) messages.push({ ai: true, text: `Perfect. Please add at least three clear photos. I’ll use the first as your cover.` });
  if (state.sellStep >= 3) messages.push({ ai: false, text: "Added 5 photos." });
  if (state.sellStep >= 3) messages.push({ ai: true, text: `<strong>Your listing is ready to review.</strong><br>I found all the details buyers need. Please check my work before creating the draft.` });
  return messages.map(m => `<div class="message-row ${m.ai ? "" : "user"}">${m.ai ? `<span class="ai-mark">${icon("sparkles")}</span>` : ""}<div class="bubble">${m.text}</div></div>`).join("");
}

function renderSell() {
  const pct = [12, 68, 82, 100][state.sellStep];
  const d = state.draft;
  app.innerHTML = `<div class="view sell-shell">
    <section class="conversation">
      <div class="conversation-head"><div class="conversation-head-row"><span class="ai-mark">${icon("sparkles")}</span><span><strong>Listing assistant</strong><small>Describe it naturally. You stay in control.</small></span></div><div class="progress-line"><span>${pct}% complete</span><div class="progress-track"><div class="progress-fill" style="width:${pct}%"></div></div><span>${state.sellStep === 3 ? "Ready" : "In progress"}</span></div></div>
      <div class="messages" id="sell-messages">${sellMessages()}${state.sellStep === 0 && !state.photoUrls.length ? `<div class="suggestions"><button class="suggestion" data-demo="dress">Use example description</button><button class="suggestion" data-demo="photos">Start with photos</button></div>${state.photoIntakeOpen ? photoIntake() : ""}` : state.sellStep === 1 ? `<div class="suggestions"><button class="suggestion" data-answer>All 3 pieces, no alterations</button><button class="suggestion">Two pieces only</button></div>` : ""}</div>
      <div class="composer-wrap"><div class="composer"><button class="icon-button" data-photo aria-label="Add photos">${icon("camera")}</button><textarea id="listing-input" rows="1" placeholder="${state.sellStep === 0 ? "Describe your item…" : state.sellStep === 2 ? "Add photos or continue typing…" : state.sellStep === 3 ? "Ask to change anything…" : "Type your answer…"}"></textarea><button class="send-button" data-send aria-label="Send">${icon("send")}</button></div><p class="composer-hint">AI can make mistakes. You’ll review every detail before anything is created.</p></div>
    </section>
    <aside class="draft-panel"><div class="draft-panel-head"><h2>Listing draft</h2><span class="completion-pill">${pct}%</span></div><div class="draft-preview"><div class="draft-image">${d.photos ? `<img src="${photos.green}" alt="Draft cover">` : `${icon("camera")}<span>Photos will appear here</span>`}</div><div class="draft-content"><p class="eyebrow">Live preview</p><h3>${d.title}</h3><div class="draft-fields"><div class="draft-field ${d.category === "—" ? "pending" : ""}"><span>Category</span><strong>${d.category}</strong></div><div class="draft-field ${d.condition === "—" ? "pending" : ""}"><span>Condition</span><strong>${d.condition}</strong></div><div class="draft-field ${d.price === "—" ? "pending" : ""}"><span>Price</span><strong>${d.price}</strong></div><div class="draft-field ${d.location === "—" ? "pending" : ""}"><span>Ships from</span><strong>${d.location}</strong></div></div></div></div><button class="button primary" data-review ${state.sellStep < 3 ? "disabled" : ""}>Review listing ${icon("arrow")}</button><button class="button ghost" data-go="inventory">Save and finish later</button></aside>
    ${reviewModal()}
  </div>`;
  document.querySelector(".sell-shell")?.insertAdjacentHTML("afterbegin", `<h1 class="sr-only">Create a listing with AI</h1>`);
  bindSell();
  document.querySelector("#sell-messages")?.scrollTo({ top: 9999 });
}

function photoIntake() {
  return `<section class="photo-intake"><div class="photo-intake-head"><span><strong>Add photos of the item</strong><small>Start with the full item, then label, details and any flaws.</small></span><span class="photo-count">${state.photoUrls.length}/8</span></div>${state.photoUrls.length ? `<div class="photo-previews">${state.photoUrls.map((url,index)=>`<div class="photo-preview"><img src="${url}" alt="Selected photo ${index+1}">${index===0?`<span class="photo-preview-badge">Cover</span>`:""}<button class="photo-remove" data-remove-photo="${index}" aria-label="Remove photo ${index+1}">${icon("x")}</button></div>`).join("")}</div>` : `<label class="photo-dropzone">${icon("camera")}<strong>Choose from your device</strong><small>JPG, PNG or WebP · up to 8 photos</small><input id="prototype-photo-input" type="file" accept="image/jpeg,image/png,image/webp" multiple hidden></label><div class="photo-intake-actions"><label class="button secondary" for="prototype-photo-input">${icon("camera")} Choose photos</label><button class="button secondary" data-sample-photos>${icon("sparkles")} Use sample photos</button></div>`}<div class="photo-guidance"><span>${icon("check")} Front and back</span><span>${icon("check")} Brand label</span><span>${icon("check")} Show flaws</span></div>${state.photoUrls.length ? `<button class="button primary photo-intake-continue" data-photos-done>Continue with ${state.photoUrls.length} photo${state.photoUrls.length===1?"":"s"}</button>` : ""}</section>`;
}

function reviewModal() {
  return `<div class="review-overlay" id="review-overlay"><div class="review-modal"><div class="modal-head"><div><p class="eyebrow">Final check</p><h2>Review your listing</h2></div><button class="icon-button" data-close-review>${icon("x")}</button></div><div class="modal-body"><img class="review-cover" src="${photos.green}" alt="Crimson suit cover"><div class="review-grid"><div class="review-field wide"><small>Title <span class="confidence">Extracted</span></small><strong>Maria B crimson embroidered three-piece</strong></div><div class="review-field"><small>Category <span class="confidence">Matched</span></small><strong>Eastern wear → Suits</strong></div><div class="review-field"><small>Price <span class="confidence">Confirmed</span></small><strong>PKR 12,500</strong></div><div class="review-field"><small>Size <span class="confidence">Confirmed</span></small><strong>Medium</strong></div><div class="review-field"><small>Condition <span class="confidence check">Please check</span></small><strong>Excellent</strong></div><div class="review-field"><small>Ships from</small><strong>Lahore</strong></div><div class="review-field"><small>Inventory</small><strong>One of one</strong></div><div class="review-field wide"><small>Description <span class="confidence">AI drafted</span></small><strong>Crimson stitched three-piece by Maria B, worn twice. Includes shirt, trousers and dupatta. No damage or alterations.</strong></div></div></div><div class="modal-actions"><button class="button secondary" data-close-review>${icon("edit")} Keep editing</button><button class="button primary" data-publish>${icon("check")} Create listing draft</button></div></div></div>`;
}

function bindSell() {
  document.querySelector('[data-demo="dress"]')?.addEventListener("click", () => advanceSell(1));
  document.querySelector('[data-demo="photos"]')?.addEventListener("click", () => { state.photoIntakeOpen = true; renderSell(); });
  document.querySelector("[data-sample-photos]")?.addEventListener("click", () => { state.photoUrls = [photos.green, photos.cream, photos.shawl, photos.pink, photos.black]; state.draft.photos = state.photoUrls.length; renderSell(); });
  document.querySelector("#prototype-photo-input")?.addEventListener("change", event => { state.photoUrls = [...event.target.files].slice(0,8).map(file=>URL.createObjectURL(file)); state.draft.photos = state.photoUrls.length; renderSell(); });
  document.querySelectorAll("[data-remove-photo]").forEach(button => button.addEventListener("click", () => { state.photoUrls = state.photoUrls.filter((_,index)=>index!==Number(button.dataset.removePhoto)); state.draft.photos = state.photoUrls.length; renderSell(); }));
  document.querySelector("[data-photos-done]")?.addEventListener("click", () => { state.photoIntakeOpen = false; renderSell(); document.querySelector("#listing-input")?.focus(); });
  document.querySelector("[data-answer]")?.addEventListener("click", () => advanceSell(2));
  document.querySelector("[data-photo]")?.addEventListener("click", () => {
    if (state.sellStep === 0) { state.photoIntakeOpen = true; renderSell(); }
    else { state.photoUrls = state.photoUrls.length ? state.photoUrls : [photos.green, photos.cream, photos.shawl, photos.pink, photos.black]; state.draft.photos = state.photoUrls.length; advanceSell(3); }
  });
  document.querySelector("[data-send]")?.addEventListener("click", () => advanceSell(Math.min(3, state.sellStep + 1)));
  document.querySelector("#listing-input")?.addEventListener("keydown", e => { if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); advanceSell(Math.min(3, state.sellStep + 1)); } });
  document.querySelector("[data-review]")?.addEventListener("click", () => document.querySelector("#review-overlay")?.classList.add("open"));
  document.querySelectorAll("[data-close-review]").forEach(el => el.addEventListener("click", () => document.querySelector("#review-overlay")?.classList.remove("open")));
  document.querySelector("[data-publish]")?.addEventListener("click", () => { showToast("Draft created — nothing is live yet"); location.hash = "inventory"; });
}

function advanceSell(step) {
  state.sellStep = step;
  if (step >= 1) Object.assign(state.draft, { title: "Maria B crimson three-piece", category: "Eastern wear · Suits", condition: "Excellent", price: "PKR 12,500", location: "Lahore" });
  if (step >= 3) state.draft.photos = 5;
  renderSell();
}

function renderInventory() {
  const rows = [
    [photos.green,"Maria B crimson three-piece","Eastern wear · Suits","Draft","1 available","PKR 12,500"],
    [photos.cream,"Ivory organza formal","Eastern wear · Formals","Live","1 available","PKR 18,000"],
    [photos.black,"Black embroidered kurta","Eastern wear · Kurtas","In review","1 available","PKR 5,200"],
    [photos.bag,"Coach Tabby shoulder bag","Bags · Shoulder bags","Live","1 available","PKR 42,000"],
    [photos.blue,"Blue linen two-piece","Eastern wear · Suits","Sold","0 available","PKR 6,400"]
  ];
  const visible = state.inventoryFilter === "All" ? rows : rows.filter(r => r[3] === state.inventoryFilter);
  app.innerHTML = `<div class="view page narrow"><div class="header-actions"><div><p class="eyebrow">Seller workspace</p><h1 class="page-title">My listings</h1><p class="page-copy">Draft, review, live, and sold inventory in one place.</p></div><button class="button primary" data-go="sell">${icon("sparkles")} Create with AI</button></div><div class="section-row"><div class="segmented">${["All","Draft","Live","Sold"].map(x => `<button data-inventory-filter="${x}" class="${state.inventoryFilter === x ? "active" : ""}">${x}</button>`).join("")}</div><span class="section-copy">${visible.length} listings</span></div><div class="inventory-table"><div class="table-row header"><span>Item</span><span>Status</span><span>Stock</span><span>Price</span><span></span></div>${visible.map(r => `<a class="table-row order-row-button" href="#listing-manage"><div class="listing-cell"><img class="listing-thumb" src="${r[0]}" alt=""><span><strong>${r[1]}</strong><small>${r[2]}</small></span></div><span class="status ${r[3] === "Live" ? "live" : r[3] === "In review" ? "review" : ""}">${r[3]}</span><span class="mono">${r[4]}</span><span class="mono">${r[5]}</span><span class="order-link-action">Manage ${icon("arrow")}</span></a>`).join("")}</div></div>`;
  document.querySelectorAll("[data-inventory-filter]").forEach(el => el.addEventListener("click", () => { state.inventoryFilter = el.dataset.inventoryFilter; renderInventory(); }));
}

function renderListingManage() {
  app.innerHTML = `<div class="view page narrow"><a class="back-link" href="#inventory">${icon("arrow-left")} My listings</a><div class="header-actions"><div><p class="eyebrow">Listing L-0284 · updated today</p><h1 class="page-title">Maria B crimson three-piece</h1><p class="page-copy">Review its catalogue data, stock, media, and publishing state.</p></div><span class="status review">Draft</span></div><div class="order-detail-grid"><main><section class="order-card"><div class="order-card-head"><h2>Listing details</h2><button class="text-link" data-go="sell">Edit with AI</button></div><div class="order-card-body"><div class="order-product"><img src="${photos.green}" alt="Maria B crimson three-piece"><span><strong>Maria B crimson three-piece</strong><small>Eastern wear → Suits</small><small>Medium · Excellent · Lahore</small></span><span class="price">PKR 12,500</span></div><div class="detail-list" style="margin-top:14px"><div class="detail-row"><span>Product type</span><strong>Eastern wear</strong></div><div class="detail-row"><span>Category</span><strong>Suits</strong></div><div class="detail-row"><span>Variant</span><strong>Medium · Crimson</strong></div><div class="detail-row"><span>Inventory</span><strong>1 available · one of one</strong></div></div></div></section><section class="order-card"><div class="order-card-head"><h2>Media quality</h2><span class="status live">Ready</span></div><div class="order-card-body"><div class="photo-previews">${[photos.green,photos.cream,photos.shawl,photos.pink,photos.black].map((url,index)=>`<div class="photo-preview"><img src="${url}" alt="Listing photo ${index+1}">${index===0?`<span class="photo-preview-badge">Cover</span>`:""}</div>`).join("")}</div><div class="photo-guidance"><span>${icon("check")} Front and back</span><span>${icon("check")} Brand label</span><span>${icon("check")} Flaw disclosure</span></div></div></section></main><aside><section class="order-card"><div class="order-card-head"><h2>Publishing checklist</h2></div><div class="order-card-body dispute-steps"><div class="dispute-step"><span class="step-number">${icon("check")}</span><span><strong>Required details</strong><small>Complete</small></span></div><div class="dispute-step"><span class="step-number">${icon("check")}</span><span><strong>Five clear photos</strong><small>Complete</small></span></div><div class="dispute-step"><span class="step-number">${icon("check")}</span><span><strong>Inventory</strong><small>Reserved when sold</small></span></div></div></section><button class="button primary" style="width:100%;margin-top:10px" data-publish-listing>Submit for review</button><button class="button ghost" style="width:100%;margin-top:8px" data-toast="Listing preview opened">Preview as buyer</button><p class="tracking-footer-note">You can keep editing until moderation begins.</p></aside></div></div>`;
  document.querySelector("[data-publish-listing]")?.addEventListener("click",()=>{showToast("Submitted for review — usually under 30 minutes");});
}

function renderOrders() {
  const orders = [
    ["PL-1048", "Maria B crimson three-piece", "@ayesha.m", "To ship", "PKR 12,500"],
    ["PL-1039", "Coach Tabby shoulder bag", "@sana.k", "In transit", "PKR 42,000"],
    ["PL-1014", "Blue linen two-piece", "@fatima", "Delivered", "PKR 6,400"]
  ];
  app.innerHTML = `<div class="view page narrow"><div class="header-actions"><div><p class="eyebrow">Seller workspace</p><h1 class="page-title">Orders</h1><p class="page-copy">Pack, ship, and follow each sale through delivery.</p></div></div><div class="inventory-table"><div class="table-row header"><span>Order</span><span>Status</span><span>Buyer</span><span>Total</span><span></span></div>${orders.map((r,i)=>`<a class="table-row order-row-button" href="#order-detail" aria-label="View order ${r[0]} for ${r[1]}"><div class="listing-cell"><span><strong>${r[1]}</strong><small>${r[0]} · ${i===0?"Today":"Earlier"}</small></span></div><span class="status ${r[3]==="Delivered"?"live":r[3]==="To ship"?"review":""}">${r[3]}</span><span class="mono">${r[2]}</span><span class="mono">${r[4]}</span><span class="order-link-action"><span>View order</span>${icon("arrow")}</span></a>`).join("")}</div></div>`;
}

function renderOrderDetail() {
  app.innerHTML = `<div class="view page narrow"><a class="back-link" href="#orders">${icon("arrow-left")} All orders</a><div class="header-actions"><div><p class="eyebrow">Order PL-1048 · placed today at 10:42</p><h1 class="page-title">Prepare this order</h1><p class="page-copy">Payment is secured. Ship by 15 August to keep the order active.</p></div><span class="status review">To ship</span></div><div class="order-detail-grid"><div><section class="order-card"><div class="order-card-head"><h2>Item</h2><button class="text-link">View listing</button></div><div class="order-card-body"><div class="order-product"><img src="${photos.green}" alt="Maria B crimson three-piece"><span><strong>Maria B crimson three-piece</strong><small>Medium · Excellent · One of one</small><small>Listing #L-0284</small></span><span class="price">PKR 12,500</span></div></div></section><section class="order-card"><div class="order-card-head"><h2>Fulfilment</h2><span class="mono">Due 15 Aug</span></div><div class="order-card-body"><div class="fulfilment-callout">${icon("clock")}<span><strong>Pack and hand over within 3 days</strong><span>The buyer chose standard delivery. We’ll track it after courier pickup.</span></span></div><div class="action-stack"><button class="button primary" data-shipped>Mark ready for pickup</button><button class="button secondary" data-go="tracking">Preview delivery tracking</button></div></div></section><section class="order-card"><div class="order-card-head"><h2>Buyer</h2><button class="text-link" data-go="seller-messages">Open conversation</button></div><div class="order-card-body"><div class="seller-card" style="margin:0"><span class="avatar">AM</span><span><strong>@ayesha.m</strong><small>12 purchases · Phone verified</small></span><span class="status live">Protected</span></div></div></section></div><aside><section class="order-card"><div class="order-card-head"><h2>Order summary</h2></div><div class="order-card-body"><div class="detail-list"><div class="detail-row"><span>Item</span><strong>PKR 12,500</strong></div><div class="detail-row"><span>Buyer protection</span><strong>Paid by buyer</strong></div><div class="detail-row"><span>Your earnings</span><strong>PKR 12,500</strong></div><div class="detail-row"><span>Payout</span><strong>After delivery</strong></div></div></div></section><section class="order-card"><div class="order-card-head"><h2>Courier pickup</h2></div><div class="order-card-body"><p class="address-block"><strong>Pickup area</strong><br>Gulberg III, Lahore<br><span class="mono">+92 300 •••• 842</span></p><div class="privacy-mask">${icon("shield")}<span>The buyer’s street address remains hidden. The courier receives it securely.</span></div></div></section><section class="order-card"><div class="order-card-head"><h2>Delivery</h2></div><div class="order-card-body"><div class="detail-list"><div class="detail-row"><span>Service</span><strong>Standard</strong></div><div class="detail-row"><span>Destination</span><strong>Islamabad</strong></div><div class="detail-row"><span>Tracking</span><strong>Created at pickup</strong></div></div></div></section></aside></div></div>`;
  document.querySelector("[data-shipped]")?.addEventListener("click", () => { location.hash = "fulfilment"; });
}

function renderTracking() {
  app.innerHTML = `<div class="view tracking-shell"><header class="checkout-top" style="padding-top:24px"><a class="wordmark" href="#home"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4 16V5.5A1.5 1.5 0 0 1 5.5 4H10a4 4 0 0 1 0 8H7"/></svg><span>Preloved</span></a><span class="checkout-safe">${icon("shield")} Order PL-1048</span></header><main class="tracking-main"><a class="back-link" href="#order-detail">${icon("arrow-left")} Order details</a><section class="tracking-hero"><div class="tracking-status"><div><p class="eyebrow">In transit · Leopard Courier</p><h1>Arriving tomorrow</h1><p>Your parcel reached the Islamabad distribution centre at 7:24 AM.</p></div><span class="status live">On schedule</span></div><div class="tracking-map" aria-label="Illustrative delivery map"><span class="courier-marker">${icon("map")}</span></div></section><div class="tracking-columns"><section class="timeline"><h2>Delivery progress</h2><div class="timeline-event done"><span class="timeline-dot">${icon("check")}</span><strong>Order confirmed</strong><small>12 Aug · 10:42 AM · Payment protected</small></div><div class="timeline-event done"><span class="timeline-dot">${icon("check")}</span><strong>Handed to courier</strong><small>13 Aug · 4:18 PM · Lahore</small></div><div class="timeline-event done"><span class="timeline-dot">${icon("check")}</span><strong>In transit to Islamabad</strong><small>13 Aug · 11:06 PM</small></div><div class="timeline-event current"><span class="timeline-dot"></span><strong>At local distribution centre</strong><small>Today · 7:24 AM · Islamabad</small></div><div class="timeline-event"><span class="timeline-dot"></span><strong>Out for delivery</strong><small>Expected tomorrow morning</small></div><div class="timeline-event"><span class="timeline-dot"></span><strong>Delivered</strong><small>Buyer confirmation releases payment</small></div></section><aside class="tracking-side"><section class="order-card"><div class="order-card-head"><h2>Your parcel</h2></div><div class="order-card-body"><div class="order-product"><img src="${photos.green}" alt="Maria B crimson three-piece"><span><strong>Maria B three-piece</strong><small>From @sarahscloset</small></span></div><div class="detail-list" style="margin-top:10px"><div class="detail-row"><span>Tracking ID</span><strong class="mono">LP-78241903</strong></div><div class="detail-row"><span>Courier</span><strong>Leopard</strong></div><div class="detail-row"><span>Delivery city</span><strong>Islamabad</strong></div></div><div class="delivery-code"><span>Share this code only at delivery</span><strong>4821</strong></div></div></section><div class="action-stack"><button class="button secondary" data-toast="Courier support preview">Get delivery help</button><button class="button ghost" data-go="messages">Message seller</button></div><p class="tracking-footer-note">The seller cannot see your delivery address.</p></aside></div></main></div>`;
  const back = document.querySelector(".tracking-main .back-link");
  if (back) { back.href = "#purchases"; back.innerHTML = `${icon("arrow-left")} My purchases`; }
}

function renderOffer() {
  const offerState = state.offerCountered ? `<div class="offer-message"><div class="offer-message-head"><strong>Sarah countered</strong><span class="offer-amount">PKR ${state.offerAmount.toLocaleString("en-PK")}</span></div><p>The counteroffer is reserved for 24 hours, but the listing remains visible until you pay.</p></div><div class="action-stack"><button class="button primary" data-go="checkout">Accept & continue to checkout</button><button class="button secondary" data-edit-offer>Make another offer</button><button class="button ghost" data-go="messages">Open conversation</button></div>` : `<div class="offer-message"><div class="offer-message-head"><strong>Your offer</strong><span class="offer-amount">PKR ${state.offerAmount.toLocaleString("en-PK")}</span></div><p>Sent to @sarahscloset. You’ll be notified when Sarah accepts, declines, or counters.</p></div><div class="action-stack"><button class="button primary" data-counteroffer>Preview seller counteroffer</button><button class="button secondary" data-go="messages">Open conversation</button></div>`;
  app.innerHTML = `<div class="view flow-page"><a class="back-link flow-back" href="#listing">${icon("arrow-left")} Back to listing</a><div><p class="eyebrow">Private offer</p><h1 class="page-title">Make Sarah an offer</h1><p class="page-copy">Offers are not binding. The item remains available until checkout is completed.</p></div><div class="flow-grid"><main><section class="flow-card"><div class="flow-card-head"><h2>${state.offerCountered ? "Counteroffer received" : state.offerSent ? "Offer sent" : "Choose your price"}</h2></div><div class="flow-card-body">${state.offerSent ? offerState : `<div class="offer-presets">${[10000,11000,11500].map(value=>`<button class="offer-preset ${state.offerAmount===value?"selected":""}" data-offer-value="${value}">PKR ${value.toLocaleString("en-PK")}</button>`).join("")}</div><form id="offer-form"><div class="offer-input"><span>PKR</span><input class="text-field" id="offer-amount" type="number" min="7500" max="12499" value="${state.offerAmount}"></div><p class="field-hint" style="margin-top:7px">Offers can be up to 40% below the listed price.</p><button class="button primary" style="width:100%;margin-top:13px" type="submit">Send offer</button></form>`}</div></section><section class="flow-card"><div class="flow-card-head"><h2>How offers work</h2></div><div class="flow-card-body policy-copy"><strong>Keep negotiation here.</strong> If accepted, return to Preloved checkout so payment protection applies. Another buyer may still purchase first.</div></section></main><aside><section class="flow-card"><div class="flow-card-body"><div class="order-product"><img src="${photos.green}" alt="Maria B crimson suit"><span><strong>Maria B crimson three-piece</strong><small>Medium · Excellent</small><small>Listed at PKR 12,500</small></span></div></div></section><section class="flow-card"><div class="flow-card-head"><h2>Seller</h2></div><div class="flow-card-body"><a class="seller-card" style="margin:0" href="#public-seller"><span class="avatar">SA</span><span><strong>@sarahscloset</strong><small>4.9 · 18 sales</small></span></a></div></section></aside></div></div>`;
  document.querySelectorAll("[data-offer-value]").forEach(button=>button.addEventListener("click",()=>{ state.offerAmount=Number(button.dataset.offerValue); renderOffer(); }));
  document.querySelector("#offer-form")?.addEventListener("submit",event=>{event.preventDefault();state.offerAmount=Number(document.querySelector("#offer-amount").value);state.offerSent=true;state.offerCountered=false;renderOffer();});
  document.querySelector("[data-counteroffer]")?.addEventListener("click",()=>{state.offerAmount=11750;state.offerCountered=true;renderOffer();setTimeout(()=>showToast("Sarah countered at PKR 11,750"),80);});
  document.querySelector("[data-edit-offer]")?.addEventListener("click",()=>{state.offerSent=false;state.offerCountered=false;renderOffer();});
}

function renderPurchases() {
  const rows=[[photos.green,"Maria B crimson three-piece","In transit","Arriving tomorrow","tracking"],[photos.blue,"Blue linen two-piece","Delivered","Check item by 14 Aug","inspection"],[photos.heels,"Nude slingback heels","Complete","Reviewed · 5 stars","review"]];
  app.innerHTML=`<div class="view page narrow"><div><p class="eyebrow">Buying</p><h1 class="page-title">My purchases</h1><p class="page-copy">Track active deliveries and finish completed orders.</p></div><div class="purchase-list">${rows.map(row=>`<a class="purchase-card" href="#${row[4]}"><img src="${row[0]}" alt=""><span><strong>${row[1]}</strong><small>Order PL-${row[4]==="tracking"?"1048":row[4]==="inspection"?"1014":"1007"}</small><small>${row[3]}</small></span><span class="purchase-action"><span class="status ${row[2]==="Complete"?"live":row[2]==="Delivered"?"review":""}">${row[2]}</span>${icon("arrow")}</span></a>`).join("")}</div></div>`;
}

function renderInspection() {
  app.innerHTML=`<div class="view flow-page"><a class="back-link flow-back" href="#purchases">${icon("arrow-left")} My purchases</a><section class="inspection-hero"><span class="success-icon">${icon("check")}</span><div><p class="eyebrow">Delivered today · 2:16 PM</p><h1>Is everything okay?</h1><p>Check the item against its photos, description, condition, and measurements before releasing payment.</p></div></section><div class="window-timer"><span>Your protected inspection window</span><strong>47h 18m remaining</strong></div><div class="flow-grid"><main><section class="flow-card"><div class="flow-card-head"><h2>Complete the order</h2><p>Your choice controls what happens to the protected payment.</p></div><div class="flow-card-body"><div class="inspection-actions"><button class="button primary" data-go="review">Everything is okay</button><button class="button secondary" data-go="dispute">I have an issue</button></div></div></section><section class="flow-card"><div class="flow-card-head"><h2>Before you decide</h2></div><div class="flow-card-body policy-copy">Compare the <strong>brand label, included pieces, flaws, colour, and measurements</strong> with the listing. Do not wash, alter, or wear the item while reporting a problem.</div></section></main><aside><section class="flow-card"><div class="flow-card-body"><div class="order-product"><img src="${photos.blue}" alt="Blue linen two-piece"><span><strong>Blue linen two-piece</strong><small>Order PL-1014</small><small>PKR 6,400</small></span></div></div></section><section class="flow-card"><div class="flow-card-head"><h2>Payment status</h2></div><div class="flow-card-body"><div class="detail-row"><span>Funds</span><strong>Protected</strong></div><div class="detail-row"><span>Seller payout</span><strong>On hold</strong></div></div></section></aside></div></div>`;
}

function renderDispute() {
  const reasons=[["Not as described","Condition, colour, size, or details differ"],["Damaged item","Damage was not disclosed"],["Missing pieces","Part of the set or bundle is absent"],["Authenticity concern","Brand or replica disclosure appears wrong"]];
  app.innerHTML=`<div class="view flow-page"><a class="back-link flow-back" href="#inspection">${icon("arrow-left")} Inspection</a><div><p class="eyebrow">Order PL-1014 · protected</p><h1 class="page-title">Report an issue</h1><p class="page-copy">Payment remains held while the case is reviewed. Submit within the 48-hour window.</p></div><div class="flow-grid"><main><form class="flow-card" id="dispute-form"><div class="flow-card-head"><h2>1. What went wrong?</h2></div><div class="flow-card-body"><div class="reason-grid">${reasons.map(([title,copy])=>`<button type="button" class="reason-card ${state.disputeReason===title?"selected":""}" data-dispute-reason="${title}"><strong>${title}</strong><small>${copy}</small></button>`).join("")}</div></div><div class="flow-card-head"><h2>2. Add photo evidence</h2><p>Required so the review can compare the item with the listing.</p></div><div class="flow-card-body"><button type="button" class="evidence-drop" data-evidence>${state.evidenceAdded?`${icon("check")}<strong>3 evidence photos added</strong><small>Tap to replace</small>`:`${icon("camera")}<strong>Add clear evidence photos</strong><small>Item, packaging, and the specific issue</small>`}</button></div><div class="flow-card-head"><h2>3. Explain the difference</h2></div><div class="flow-card-body"><textarea class="text-field" style="min-height:95px;padding-top:11px" placeholder="Describe what you expected and what arrived"></textarea><button class="button primary" style="width:100%;margin-top:12px" type="submit">Open protected dispute</button></div></form></main><aside><section class="flow-card"><div class="flow-card-head"><h2>What happens next</h2></div><div class="flow-card-body dispute-steps"><div class="dispute-step"><span class="step-number">1</span><span><strong>Funds stay held</strong><small>No payout during review.</small></span></div><div class="dispute-step"><span class="step-number">2</span><span><strong>Seller responds</strong><small>Both sides can add evidence.</small></span></div><div class="dispute-step"><span class="step-number">3</span><span><strong>Decision within 72h</strong><small>Refund, release, or split resolution.</small></span></div></div></section></aside></div></div>`;
  document.querySelectorAll("[data-dispute-reason]").forEach(button=>button.addEventListener("click",()=>{state.disputeReason=button.dataset.disputeReason;renderDispute();}));
  document.querySelector("[data-evidence]")?.addEventListener("click",()=>{state.evidenceAdded=true;renderDispute();});
  document.querySelector("#dispute-form")?.addEventListener("submit",event=>{event.preventDefault();if(!state.disputeReason||!state.evidenceAdded){showToast("Choose a reason and add photo evidence");return;}location.hash="dispute-status";});
}

function renderDisputeStatus() {
  app.innerHTML=`<div class="view auth-shell"><div class="auth-brand"><a class="wordmark" href="#home"><svg viewBox="0 0 20 20"><path d="M4 16V5.5A1.5 1.5 0 0 1 5.5 4H10a4 4 0 0 1 0 8H7"/></svg><span>Preloved</span></a></div><section class="success-card"><span class="success-icon" style="color:var(--caution);background:var(--caution-soft)">${icon("clock")}</span><p class="eyebrow">Dispute D-204 · funds held</p><h1>Your report is under review</h1><p>We notified the seller and protected your payment. You’ll receive an update within 72 hours.</p><button class="button primary" data-go="messages">Open case conversation</button><button class="button secondary" data-go="purchases">My purchases</button></section></div>`;
}

function renderReview() {
  app.innerHTML=`<div class="view auth-shell"><div class="auth-brand"><a class="wordmark" href="#home"><svg viewBox="0 0 20 20"><path d="M4 16V5.5A1.5 1.5 0 0 1 5.5 4H10a4 4 0 0 1 0 8H7"/></svg><span>Preloved</span></a></div><section class="auth-card"><div class="auth-card-body"><p class="eyebrow">Order complete</p><h1>How was your experience?</h1><p class="auth-card-copy">Reviews come only from completed purchases and help the next buyer decide.</p><div class="rating-row">${[1,2,3,4,5].map(value=>`<button class="rating-star ${value<=state.rating?"active":""}" data-rating="${value}" aria-label="${value} stars">★</button>`).join("")}</div><div class="review-tags">${["As described","Quick shipping","Careful packaging","Helpful seller"].map(tag=>`<button class="review-tag" data-review-tag>${tag}</button>`).join("")}</div><textarea class="text-field" style="min-height:90px;margin-top:13px;padding-top:10px" placeholder="Share something useful for another buyer"></textarea><button class="button primary" style="width:100%;margin-top:13px" data-submit-review>Publish review</button><p class="form-footnote">Shown as @habibk · switch to “Verified buyer” in privacy settings.</p></div></section></div>`;
  document.querySelectorAll("[data-rating]").forEach(button=>button.addEventListener("click",()=>{state.rating=Number(button.dataset.rating);renderReview();}));
  document.querySelectorAll("[data-review-tag]").forEach(button=>button.addEventListener("click",()=>button.classList.toggle("selected")));
  document.querySelector("[data-submit-review]")?.addEventListener("click",()=>{location.hash="purchases";setTimeout(()=>showToast("Review published — payment released"),80);});
}

function renderFulfilment() {
  const methods=[["map","dropoff","Drop off nearby","Show a QR—no printer needed"],["clock","pickup","Courier pickup","Choose a batched pickup window"],["send","self","Ship it yourself","Enter carrier tracking after handoff"]];
  app.innerHTML=`<div class="view page narrow"><a class="back-link" href="#order-detail">${icon("arrow-left")} Order PL-1048</a><div><p class="eyebrow">Fulfilment</p><h1 class="page-title">How will you hand over the parcel?</h1><p class="page-copy">Choose the most practical option. The buyer’s address always stays hidden.</p></div><div class="order-detail-grid"><main><section class="order-card"><div class="order-card-head"><h2>Handover method</h2></div><div class="order-card-body fulfilment-methods">${methods.map(([iconName,key,title,copy])=>`<button class="fulfilment-method ${state.fulfilmentMethod===key?"selected":""}" data-method="${key}">${icon(iconName)}<span><strong>${title}</strong><small>${copy}</small></span></button>`).join("")}</div></section><section class="order-card"><div class="order-card-head"><h2>${state.fulfilmentMethod==="dropoff"?"Nearest drop-off":state.fulfilmentMethod==="pickup"?"Pickup window":"Carrier tracking"}</h2></div><div class="order-card-body">${state.fulfilmentMethod==="dropoff"?`<div class="detail-row"><span>Leopards Gulberg Point</span><strong>0.8 km</strong></div><div class="detail-row"><span>Open today</span><strong>Until 8 PM</strong></div>`:state.fulfilmentMethod==="pickup"?`<div class="delivery-options"><label class="choice-tile selected"><input type="radio" checked><span><strong>Tomorrow</strong><small>10 AM–1 PM</small></span></label><label class="choice-tile"><input type="radio"><span><strong>Tomorrow</strong><small>2–5 PM</small></span></label></div>`:`<div class="form-grid"><div class="field-group"><label>Carrier</label><select class="select-field"><option>Leopards</option><option>TCS</option><option>M&P</option></select></div><div class="field-group"><label>Tracking number</label><input class="text-field" placeholder="Enter after shipping"></div></div>`}</div></section></main><aside><div class="qr-card"><div class="qr-grid"></div><strong>PL-1048-7824</strong><small>Show this at drop-off. Nothing to print.</small></div><button class="button primary" style="width:100%;margin-top:10px" data-confirm-handover>Confirm handover plan</button><p class="tracking-footer-note">Label activates after the first courier scan.</p></aside></div></div>`;
  document.querySelectorAll("[data-method]").forEach(button=>button.addEventListener("click",()=>{state.fulfilmentMethod=button.dataset.method;renderFulfilment();}));
  document.querySelector("[data-confirm-handover]")?.addEventListener("click",()=>{location.hash="order-detail";setTimeout(()=>showToast("Handover plan saved"),80);});
}

function renderPublicSeller() {
  app.innerHTML=`<div class="view">${catalogNav()}<div class="page marketplace-page"><a class="back-link" href="#listing">${icon("arrow-left")} Back to listing</a><section class="flow-card"><div class="seller-cover"></div><div class="seller-public-head"><span class="avatar">SA</span><div><h1>@sarahscloset</h1><p>Sarah’s occasion wardrobe · Lahore · Joined March 2025</p></div><button class="button secondary" style="margin-left:auto" data-go="messages">Message seller</button></div><div class="seller-trust-grid"><div class="trust-stat"><strong>4.9 ★</strong><small>24 verified reviews</small></div><div class="trust-stat"><strong>18</strong><small>Items sold</small></div><div class="trust-stat"><strong>&lt; 1 hour</strong><small>Response time</small></div><div class="trust-stat"><strong>96%</strong><small>Ships on time</small></div></div></section><div class="section-row"><div><h2 class="section-heading">Sarah’s listings</h2><p class="section-copy">Available pieces from this wardrobe.</p></div></div><div class="product-grid">${products.slice(0,4).map(productCard).join("")}</div><div class="section-row"><div><h2 class="section-heading">Verified buyer reviews</h2></div></div><section class="flow-card"><div class="flow-card-body"><div class="review-row"><div class="review-row-head"><strong>@ayesha.m · 5 ★</strong><time>2 weeks ago</time></div><p>Exactly as described and packed carefully. The measurements were accurate.</p></div><div class="review-row"><div class="review-row-head"><strong>Verified buyer · 5 ★</strong><time>1 month ago</time></div><p>Quick shipping and very responsive before I ordered.</p></div></div></section></div></div>`;
}

function renderPayoutSetup() {
  app.innerHTML=`<div class="view page narrow"><a class="back-link" href="#payouts">${icon("arrow-left")} Payouts</a><div><p class="eyebrow">One-time setup</p><h1 class="page-title">Verify and choose where you’re paid</h1><p class="page-copy">Required before the first withdrawal. Identity documents are deleted after review.</p></div><div class="flow-grid"><main><section class="flow-card"><div class="flow-card-head"><h2>1. Identity review</h2><p>Use clear, uncropped photographs. This is never public.</p></div><div class="flow-card-body"><div class="document-grid">${["CNIC front","CNIC back","Selfie holding CNIC"].map((label,index)=>`<button class="document-slot ${index<state.payoutDocuments?"added":""}" data-document="${index}">${index<state.payoutDocuments?icon("check"):icon("camera")}<strong>${label}</strong><small>${index<state.payoutDocuments?"Added":"Tap to add"}</small></button>`).join("")}</div><button class="button secondary" style="width:100%;margin-top:9px" data-sample-documents>Use sample documents</button></div></section><section class="flow-card"><div class="flow-card-head"><h2>2. Payout destination</h2></div><div class="flow-card-body"><div class="delivery-options"><label class="choice-tile selected"><input type="radio" name="payout" checked><span><strong>JazzCash</strong><small>Usually within minutes</small></span></label><label class="choice-tile"><input type="radio" name="payout"><span><strong>Easypaisa</strong><small>Usually within minutes</small></span></label><label class="choice-tile"><input type="radio" name="payout"><span><strong>Bank / IBFT</strong><small>1–2 business days</small></span></label></div><div class="field-group" style="margin-top:12px"><label>Account or mobile number</label><input class="text-field mono" value="0300 1234567"></div></div></section></main><aside><section class="flow-card"><div class="flow-card-head"><h2>Privacy safeguards</h2></div><div class="flow-card-body policy-copy">Documents use a <strong>separate private store</strong>, have no public URLs, and are deleted after a decision. Every reviewer view is audited.</div></section><button class="button primary" style="width:100%;margin-top:10px" data-submit-payout>Submit for review</button><p class="tracking-footer-note">Typical review time: within one business day.</p></aside></div></div>`;
  document.querySelectorAll("[data-document]").forEach(button=>button.addEventListener("click",()=>{state.payoutDocuments=Math.max(state.payoutDocuments,Number(button.dataset.document)+1);renderPayoutSetup();}));
  document.querySelector("[data-sample-documents]")?.addEventListener("click",()=>{state.payoutDocuments=3;renderPayoutSetup();});
  document.querySelector("[data-submit-payout]")?.addEventListener("click",()=>{if(state.payoutDocuments<3){showToast("Add all three identity photographs");return;}location.hash="payouts";setTimeout(()=>showToast("Verification submitted — earnings remain safe"),80);});
}

function renderPayouts() {
  app.innerHTML = `<div class="view page narrow"><div><p class="eyebrow">Seller workspace</p><h1 class="page-title">Payouts</h1><p class="page-copy">Your cleared earnings and money still protected in active orders.</p></div><div class="settings-grid"><section class="settings-card"><p class="eyebrow">Available</p><h2 style="font:600 24px var(--mono);margin-top:8px">PKR 6,400</h2><p class="section-copy">Ready to withdraw after payout setup.</p><button class="button primary" style="margin-top:18px" data-toast="Payout setup preview">Set up payouts</button></section><section class="settings-card"><p class="eyebrow">Pending</p><h2 style="font:600 24px var(--mono);margin-top:8px">PKR 54,500</h2><p class="section-copy">Released after buyers confirm delivery.</p></section></div><div class="section-row"><div><h2 class="section-heading">Recent activity</h2><p class="section-copy">A clear ledger of seller earnings.</p></div></div><div class="inventory-table"><div class="table-row header"><span>Order</span><span>Status</span><span>Date</span><span>Amount</span><span></span></div><div class="table-row"><div class="listing-cell"><span><strong>Blue linen two-piece</strong><small>PL-1014</small></span></div><span class="status live">Cleared</span><span class="mono">11 Aug</span><span class="mono">PKR 6,400</span><span></span></div><div class="table-row"><div class="listing-cell"><span><strong>Coach Tabby shoulder bag</strong><small>PL-1039</small></span></div><span class="status review">Pending</span><span class="mono">12 Aug</span><span class="mono">PKR 42,000</span><span></span></div></div></div>`;
  const setup = document.querySelector('[data-toast="Payout setup preview"]');
  if (setup) { setup.removeAttribute("data-toast"); setup.dataset.go = "payout-setup"; }
  document.querySelector(".inventory-table")?.insertAdjacentHTML("afterend", `<div class="action-stack" style="margin-top:14px"><button class="button secondary" data-toast="2026 tax statement downloaded">Download annual tax statement</button></div>`);
}

function renderMessages() {
  app.innerHTML = `<div class="view message-layout"><aside class="thread-list" id="thread-list"><div class="thread-head"><p class="eyebrow">Conversations</p><h1>Messages</h1></div>${[["SA","Sarah Ahmed","Is the price negotiable?","2m"],["AM","Ayesha Malik","Your parcel has arrived","1h"],["FK","Fatima Khan","Thank you!","Yesterday"],["MN","Mahnoor","Could you share measurements?","Mon"]].map((t,i) => `<button class="thread ${i===0?"active":""}" data-thread><span class="avatar">${t[0]}</span><span class="thread-content"><span class="thread-line"><strong>${t[1]}</strong><time>${t[3]}</time></span><p>${t[2]}</p></span></button>`).join("")}</aside><section class="chat" id="chat"><div class="chat-head"><button class="icon-button" data-chat-back aria-label="Back">${icon("arrow-left")}</button><span class="avatar">SA</span><span><strong>Sarah Ahmed</strong><small>Usually replies in a few minutes</small></span><div class="chat-item"><img src="${photos.green}" alt=""><span>Maria B suit<br><strong>PKR 12,500</strong></span></div></div><div class="chat-body"><p class="chat-date">Today</p><div class="message-row"><div class="bubble">Hi! Is the price negotiable?</div></div><div class="message-row user"><div class="bubble">I can do PKR 11,500 if that works for you.</div></div><div class="message-row"><div class="bubble">That works. Are all three pieces included?</div></div></div><div class="chat-composer"><input id="chat-input" placeholder="Write a message…"><button class="send-button" data-chat-send>${icon("send")}</button></div></section></div>`;
  document.querySelectorAll("[data-thread]").forEach(el => el.addEventListener("click", () => { document.querySelector("#thread-list").classList.add("chat-open"); document.querySelector("#chat").classList.add("mobile-open"); }));
  document.querySelector("[data-chat-back]")?.addEventListener("click", () => { document.querySelector("#thread-list").classList.remove("chat-open"); document.querySelector("#chat").classList.remove("mobile-open"); });
  document.querySelector("[data-chat-send]")?.addEventListener("click", () => { const input = document.querySelector("#chat-input"); if (input.value.trim()) { showToast("Message sent"); input.value = ""; } });
}

function renderProfile() {
  app.innerHTML = `<div class="view page narrow"><div class="profile-head"><span class="avatar">HK</span><div><p class="eyebrow">Individual seller</p><h1>Habib Khan</h1><p>@habibk · Lahore · Member since August 2026</p></div><div class="profile-stats"><div class="profile-stat"><strong>12</strong><small>Listings</small></div><div class="profile-stat"><strong>18</strong><small>Sales</small></div><div class="profile-stat"><strong>4.9</strong><small>Rating</small></div></div></div><div class="settings-grid"><section class="settings-card"><h2>Account</h2><div class="settings-row"><span>Phone number</span><strong>+92 300 •••• 842</strong></div><div class="settings-row"><span>Username</span><strong>@habibk</strong></div><div class="settings-row"><span>Location</span><strong>Lahore</strong></div><div class="settings-row"><span>Language</span><strong>English</strong></div></section><section class="settings-card"><h2>Selling</h2><div class="settings-row"><span>Seller status</span><span class="status live">Verified</span></div><div class="settings-row"><span>Storefront</span><strong>Habib’s wardrobe</strong></div><div class="settings-row"><span>Payout details</span><strong>Not added</strong></div><div class="settings-row"><span>Vacation mode</span><strong>Off</strong></div></section><section class="settings-card"><h2>Safety & privacy</h2><div class="settings-row"><span>Profile visibility</span><strong>Private</strong></div><div class="settings-row"><span>Blocked accounts</span><strong>0</strong></div><div class="settings-row"><span>Sign-in security</span><strong>Phone OTP</strong></div></section><section class="settings-card"><h2>Prototype shortcuts</h2><div class="settings-row"><span>Colour theme</span><button class="text-link accent" data-theme-toggle>Switch theme</button></div><div class="settings-row"><span>Restart AI demo</span><button class="text-link accent" data-reset-demo>Reset</button></div></section></div></div>`;
  document.querySelector(".settings-grid")?.insertAdjacentHTML("beforebegin", `<section class="flow-card" style="margin-bottom:16px"><div class="flow-card-head"><h2>Buying</h2><p>Orders, delivery progress, inspection, and reviews.</p></div><div class="flow-card-body"><button class="button secondary" data-go="purchases">View my purchases ${icon("arrow")}</button></div></section>`);
  bindThemeButtons();
  document.querySelector("[data-reset-demo]")?.addEventListener("click", () => { state.sellStep = 0; state.photoIntakeOpen = false; state.photoUrls = []; state.draft = { title: "Untitled listing", category: "—", condition: "—", price: "—", location: "—", photos: 0 }; showToast("AI listing demo reset"); });
}

function bindPageEvents() {
  document.querySelectorAll("[data-go]").forEach(el => el.addEventListener("click", event => {
    const destination = el.dataset.go;
    if (destination === "sell" && !state.sellerEnabled) {
      event.preventDefault();
      beginAuthentication("sell");
      return;
    }
    location.hash = destination;
  }));
  document.querySelector("[data-buy]")?.addEventListener("click", () => state.authenticated ? location.hash = "checkout" : beginAuthentication("buy"));
  document.querySelector("[data-offer]")?.addEventListener("click", () => state.authenticated ? location.hash = "offer" : beginAuthentication("offer"));
  document.querySelectorAll("[data-open-listing]").forEach(el => el.addEventListener("click", e => { if (!e.target.closest("[data-save]")) location.hash = "listing"; }));
  document.querySelectorAll("[data-save]").forEach(el => el.addEventListener("click", e => { e.stopPropagation(); el.classList.toggle("saved"); showToast(el.classList.contains("saved") ? "Saved to your shortlist" : "Removed from saved"); }));
  document.querySelectorAll("[data-toast]").forEach(el => el.addEventListener("click", () => showToast(el.dataset.toast)));
}

function bindThemeButtons() {
  document.querySelectorAll("[data-theme-toggle]").forEach(button => {
    if (button.dataset.bound) return;
    button.dataset.bound = "true";
    button.addEventListener("click", () => {
      const root = document.documentElement;
      root.dataset.theme = root.dataset.theme === "dark" ? "light" : "dark";
      localStorage.setItem("preloved-prototype-theme", root.dataset.theme);
    });
  });
}

function showToast(message) {
  const toast = document.querySelector(".toast");
  toast.querySelector("span").textContent = message;
  toast.classList.add("show");
  window.clearTimeout(showToast.timer);
  showToast.timer = window.setTimeout(() => toast.classList.remove("show"), 2400);
}

function navigate() {
  const route = location.hash.slice(1).split("?")[0] || "home";
  document.body.classList.toggle("public-view", ["home", "search", "listing", "public-seller"].includes(route));
  document.body.classList.toggle("auth-view", ["auth", "seller-onboarding", "checkout", "payment-redirect", "order-success", "tracking", "dispute-status", "review"].includes(route));
  document.body.classList.toggle("seller-view", ["sell", "inventory", "listing-manage", "orders", "order-detail", "fulfilment", "payouts", "payout-setup", "seller-messages", "seller-profile"].includes(route));
  document.body.classList.toggle("member-view", ["saved", "messages", "profile", "offer", "purchases", "inspection", "dispute"].includes(route));
  const sectionTitles = { sell: "Create listing", inventory: "Listings", "listing-manage": "Manage listing", orders: "Orders", "order-detail": "Order PL-1048", fulfilment: "Fulfilment", payouts: "Payouts", "payout-setup": "Payout setup", "seller-messages": "Messages", "seller-profile": "Seller profile" };
  const sellerTitle = document.querySelector("#seller-section-title");
  if (sellerTitle) sellerTitle.textContent = sectionTitles[route] || "Seller workspace";
  (routes[route] || renderHome)();
  document.querySelectorAll("[data-nav]").forEach(link => link.classList.toggle("active", link.dataset.nav === route));
  bindPageEvents();
  bindThemeButtons();
  app.focus({ preventScroll: true });
  window.scrollTo(0, 0);
}

document.documentElement.dataset.theme = localStorage.getItem("preloved-prototype-theme") || "dark";
window.addEventListener("hashchange", navigate);
document.addEventListener("keydown", event => {
  if (event.key === "/" && !/INPUT|TEXTAREA/.test(document.activeElement.tagName)) { event.preventDefault(); location.hash = "search"; }
  if (event.key === "Escape" && location.hash === "#search") { state.query = ""; location.hash = "home"; }
});
bindThemeButtons();
navigate();
