# JavaScript and web API compatibility

Part of the MOB3 agent guidance. Start at [AGENTS.md](../../AGENTS.md) for the working
agreement, the non-negotiable constraints and the change protocol.

MOB3 targets core DOM plus jQuery-era libraries, not a modern browser
platform. Keep this list current when the JS surface changes.

Works well:
- goja language level: ES5.1 plus much of ES6 (classes, arrows, generators,
  async/await, Promise, Map/Set, Symbol, Proxy, typed arrays).
- DOM core: tree queries and mutation, attributes, `classList`, inline
  `style`, `textContent`/`innerText`/`innerHTML`, cloning, selectors,
  `getBoundingClientRect` (coarse), `getComputedStyle`, `ownerDocument`,
  `defaultView`, `document.implementation`. `children`/`childNodes` are live
  array-like collections with index, `length`, `item` and iteration, so moving
  a child while looping over them advances the loop. `offsetWidth`/`offsetHeight` and
  the rectangle read inline and computed CSS first, then a laid-out box, so
  scripted measurements work before the next layout (used by slide-out menus).
  Form controls reflect the `disabled` property to its attribute, so clearing
  it from script makes the control clickable. A `Window` constructor is global
  and the global object inherits `Window.prototype`, so `window instanceof
  Window` is true. SVG element constructors include
  `SVGElement`, `SVGSVGElement` and `SVGPathElement`, so libraries that extend
  `SVGPathElement.prototype` can finish loading; path geometry methods such as
  `getTotalLength`/`getPointAtLength` and path-segment creation are not
  implemented.
- Events: Event/CustomEvent/UI/Mouse/Keyboard/Focus/Input/Pointer/Error/Message/Progress constructors, `createEvent`, bubbling `dispatchEvent`, `preventDefault`, `composedPath` on scripted and browser-generated events, `element.click()`, inline `onclick`, element `onload`/`onerror` properties, and `<body onload>` as a window load handler.
- Network: `fetch`, `Headers`/`Request`/`Response`, `XMLHttpRequest`, cookies,
  same-origin and CORS cross-origin requests (including the OPTIONS preflight a
  non-simple method or header requires) and `fetch` with `mode: "no-cors"`
  (opaque response), `URL`/`URLSearchParams`. Credentialed cross-origin
  requests are not sent. An
  `XMLHttpRequest` is an `EventTarget` (`instanceof` and `addEventListener`/
  `removeEventListener`/`dispatchEvent` on its prototype), so DOM shims leave
  the native constructor alone.
- Storage: in-memory `localStorage`/`sessionStorage` (`getItem`/`setItem`/
  `removeItem`/`clear`, `length`, and named property get/set/delete) and
  `document.cookie`. `localStorage` and cookies are saved with a profile;
  `sessionStorage` is not.
- Canvas: `getContext("2d")` is a no-op context with the common method surface;
  no pixels and no WebGL.
- Native `<dialog>` open/close state: `open`, `returnValue`, `show()`,
  `showModal()` and `close()`.
- URL-valued DOM properties: `href` and `src` reflect an absolute URL resolved
  against the document base, as they do in a browser; `getAttribute` keeps the
  raw attribute value and returns `null` for a missing attribute, which
  selector libraries and delegated event handlers rely on. `window.location = value` and `document.location = value`
  stringify the value and queue a navigation, so assigning a URL-like object
  works. A `NamedNodeMap` exposes each attribute by name as well as by index.
- Shadow DOM: `attachShadow` returns a detached `ShadowRoot` that holds nodes
  and supports the usual DOM methods, but its content is not laid out or matched
  by page selectors; `host.shadowRoot` is null for a closed root.
- Compatibility shims (`js_compat.go`): `dataset`, `outerHTML`,
  `insertAdjacentElement/Text`, `getAttributeNames`, `toggleAttribute`,
  `compareDocumentPosition`, `normalize`, `focus`/`blur`/`scrollIntoView`,
  `getClientRects`, `Range`/`Selection`/`getSelection`,
  `createTreeWalker`/`createNodeIterator`, `TextEncoder`/`TextDecoder`,
  `crypto.getRandomValues`/`randomUUID`, `structuredClone`, `AbortController`/
  `AbortSignal`, `btoa`/`atob`, `Blob`/`File`/`FileList`/`FileReader`, `FormData`,
  `URL.createObjectURL` and `queueMicrotask`.
- Platform stubs (`js_stubs.go`): `EventTarget`, `NodeList`/`HTMLCollection`,
  `DOMStringMap`, `CSS` (`escape`, and a `supports` that reflects the engine's
  supported properties and @supports conditions), `ShadowRoot` and
  `attachShadow`, a `customElements` registry that upgrades defined elements,
  `IntersectionObserver`/`ResizeObserver` (one synthetic entry),
  `PerformanceObserver` (inert), `Path2D`, an in-memory `ReadableStream`,
  inert `Worker`, Web Animations, and isolated iframe content documents (a
  synthetic `load` fires after insertion).
- Modules (`js_modules.go`): `<script type="module">` and dynamic `import()`
  load a linked graph with real namespaces and `import.meta.url`. Relative and
  absolute specifiers work, and bare package specifiers resolve through the
  document import map (exact and trailing-slash entries; scopes ignored).
- Dynamic scripts (`js_dynamic.go`): a `<script>` element inserted through a DOM method after parsing runs once it is connected to the document — inline and `src` classic scripts, inline and `src` modules, with the same MIME rule and cache as parser scripts. A `blob:` URL registered by `URL.createObjectURL` is read from the runtime's blob table instead of the network, for classic and module scripts. `script.type` reflects its attribute so `createElement("script"); script.type = "module"` works, and `document.currentScript` names the running script. Inline scripts run at insertion; external `src` scripts join a FIFO queue and run one per engine turn. On success the element fires `load` and its `readyState` moves from `loading` to `loaded`; a fetch or execution failure fires `error`. The `onload`/`onerror` element properties and `addEventListener` both receive the event, which does not bubble. `nomodule` is skipped, and the page-wide script cap applies. `defer`/`async` ordering is still ignored.
- `document.write` (`js_web.go`): during the load phase the fragment's scripts run before the remaining parser scripts; inline written scripts run next, external ones are fetched during the write and run in order. After load, write implies `document.open`, replacing the document; following writes append until `document.close`, and scripts written after load are not executed.
- Inserted stylesheets (`dynamic_style.go`): a `<link rel=stylesheet>` added
  through a DOM method is fetched and its rules join the author cascade after
  the existing rules. A queued `load` event follows insertion so preload
  helpers that listen after `appendChild` resolve; `rel`, `as`, `crossOrigin`
  and `media` are reflected properties.
- Window utilities include `document.currentScript` and a reflected
  `script.type`; both are needed by ordinary bootstraps that remove themselves
  or inject a module entry point.
- `window.open(url)` opens one new foreground tab directly after the current
  tab from a click, a content key press or the console input. New-tab calls
  need transient activation: it lasts five seconds and the call consumes it, so
  one gesture opens one tab, and calls outside a gesture are blocked and return
  `null`. It returns a minimal live window stub with `closed`, no-op
  `close`/`focus`/`blur`/`postMessage` and `location.href`. `_self`, `_top` and
  `_parent` navigate the current tab without needing a gesture; other targets
  open a new tab each time, since named windows are not reused. `window.opener`, cross-tab messaging and
  `about:` targets other than `about:blank` are not supported, and `-mcp` has
  no tabs.

Form IDL (supported subset and gaps):
- Working: `value` on `input`/`textarea`/`select` (reading a select returns
  its selected option; assigning selects the first matching option),
  `checked`, `disabled`, `readOnly`, `required`, `multiple`, `name`, `type`
  (normalized getter and setter for input/button, `select-one`/
  `select-multiple`, `textarea`), `placeholder`, `maxLength`, `form`,
  `form.action` (resolved absolute URL), `form.method`, `form.target`,
  `label.htmlFor`, `label.control`, `option.value` (falling back to the
  option text), `option.selected`, `select.value`, `select.selectedIndex`,
  `select.options` (a plain array snapshot), `form.elements` (a live
  collection with indexed, `item()`, `namedItem()` and named access; duplicate
  names such as a radio group return a `RadioNodeList`-style object whose
  `value` reads and checks the group), `form.submit()`, `form.reset()`,
  `form.requestSubmit(submitter?)`, and the `input`/`change`/`submit`/`reset`
  events. `element.click()` runs the default activation after its click event
  unless a handler prevents it: follow a link, submit or reset a form, toggle a
  checkbox/radio, focus a text control, or open the file picker. The
  activated submit button's `name`/`value` (or the `requestSubmit` submitter)
  is part of the request.
- Not exposed: `pattern`, `min`/`max`/`step`, `defaultValue`/
  `defaultChecked`; `select.size`/`add()`/`remove()`, `option.text`/`index`/
  `defaultSelected`; `textarea.rows`/`cols` and the selection API
  (`selectionStart`/`selectionEnd`/`setSelectionRange()`/`select()`);
  `input.files`, `labels`, `validity`, `validationMessage`,
  `checkValidity()`, `reportValidity()`, `setCustomValidity()`;
  `fieldset.elements`; `form.enctype`/`encoding`/`acceptCharset`/
  `autocomplete`/`noValidate`.
  Also absent: `accept`, `capture`, `list`, `dirname`, `size`,
  `indeterminate`, the submit-button `formAction`/`formEnctype`/`formMethod`/
  `formNoValidate`/`formTarget` overrides, and `form.rel`.
  `form.reset()` restores the parsed `checked`/`selected` baseline; scripted
  changes to those attributes after parsing are not tracked. `requestSubmit()`
  uses the same basic required-field check as a click but does not fire
  `invalid` events, and `submit` events do not carry a `submitter` property.
- `document.forms` is a live array-like collection with indexed, `item()`,
  `namedItem()` and named access by form `name`/`id`; the other document
  collections (`images`, `links`, `anchors`, `scripts`, `forms` siblings) stay
  plain arrays. `select.options` is a snapshot rather than a live collection.
  `element.click()` on a `<select>` does not open the popup, which stays a
  user-interface action. The `form="id"` attribute is ignored; only an ancestor
  form is associated.

Intentional limits of the shims:
- `structuredClone` covers primitives, plain objects, arrays, Date, Map, Set
  and ArrayBuffer; typed arrays become plain arrays. Functions throw.
- `AbortController` only rejects a `fetch` that has not started yet; requests
  are synchronous under the hood and its signal cannot cancel one mid-flight.
  The browser's own Esc/Ctrl-C abort and tab close do cancel the tab's
  in-flight script requests, so a page looping on fetches cannot hold the loop.
- `FormData` and Blob object URLs are in-memory only. File inputs expose their
  selected `File` metadata through `input.files`, and `File.slice` returns a
  range-backed Blob. The picker selects one file per input. `fetch`/XHR
  serialize `FormData` with `File`/`Blob` parts into a multipart request; file
  slices are read from the app-owned reader. The whole request body remains
  subject to the 12 MiB host request cap, so chunked uploaders must keep each
  request below it. Blob image loading and general request-body streaming are
  still not implemented.
- `MutationObserver` is a no-op, `MessageChannel` is timer-backed,
  `getSelection`/`Range` are informational, and `TreeWalker` rebuilds the
  preorder list on each step.
- Measurement APIs are coarse: `getBoundingClientRect`/`getClientRects` union
  the element's laid-out fragments and block box, so they are exact to the
  terminal cell; `getComputedStyle` and `offsetWidth`/`offsetHeight` compute an
  element's style on demand when a script created it after the last layout,
  using the layout's cached rule index and the declared `min-width` as the
  width fallback. An element created and measured in one turn still has no
  laid-out box until the next rebuild.
- Observers are synthetic: `IntersectionObserver`/`ResizeObserver` fire once
  and do not follow scrolling or resizing. `ReadableStream` is an in-memory
  reader, `Worker` never runs, and iframe documents are inert stubs.
- Inline `style` exposes `transition`/`transform`, animation properties and
  their vendor-prefixed aliases so libraries' CSS feature detection succeeds,
  but transitions and animations are not rendered.
- `defer`/`async` ordering is ignored: parser scripts run after load in document order. Inline inserted scripts run at insertion; external `src` scripts are queued one per turn.

Known unsupported families (do not present these as available):
- Platform: WebAssembly, real Workers/SharedWorker/ServiceWorker threads
  (`Worker` is an inert stub), WebSocket, EventSource, IndexedDB, Cache API,
  WebAudio, WebGL, WebRTC, Notifications, geolocation, clipboard, permissions,
  mediaDevices, PaymentRequest.
- DOM: Shadow DOM (`attachShadow` and rendered shadow content), custom element
  lifecycle callbacks and attribute reactivity, real asynchronous
  Intersection/Resize/Performance observers (observers fire one synthetic
  entry), iframe browsing contexts (inert stub), and video/audio playback.
- Network/browser: streaming fetch, upload progress, credentialed cross-origin
  requests, readable `no-cors` responses (they are
  opaque: status 0, empty body and headers), `sendBeacon` (the call is accepted
  but delivers nothing),
  full History API (`pushState`/`replaceState` are no-ops, `back`/`forward`
  are stubs).
- CSS/layout: full flexbox (column `justify-content` supports start, center
  and end; `space-*` values and `align-items` are not applied), grid
  `align-content`/`place-content`, implicit
  `grid-auto-rows`/`grid-auto-columns` sizing and `subgrid`, floats inside
  inline wrappers and across nested blocks, float edge cases that cross nested
  formatting contexts, sticky offsets other than `top`, nested `z-index`
  stacking contexts, animations, transitions, generated content beyond literal
  `::before`/`::after` strings (`attr()`, counters, images), repeating
  background tiles and conic gradients.

Do not add a stub just to silence an error when a library would then depend on
behavior MOB3 cannot provide; document it here instead or implement the real
subset.
