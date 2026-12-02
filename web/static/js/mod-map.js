// mod-map.js: the map of one moderator list (quick 261201-mmp, owner
// 2026-12-01 on the moderator screen: "i think we should add like map option
// on the moderator page. if you click the symbol all the flagged reports will
// be shown there", then "build it"). moderate.js owns the view, the address
// and the lists; this file only draws the pins it is given and says which one
// was opened.
//
// The map stack is the main page's own: Leaflet, with the OpenFreeMap vector
// basemap drawn by MapLibre GL through the MapLibre Leaflet bridge, and the
// OpenStreetMap raster tiles where the browser has no WebGL2 or the vector
// scripts did not load. Nothing of it is fetched until the first map is shown,
// so a moderator who never presses the map button pays nothing. The addresses
// and the SRI hashes below are byte for byte the ones of index.html.tmpl
// (TestModMapLoadsTheMainMapStack). Only a failed Leaflet is fatal: without
// MapLibre or the bridge the raster fallback draws, as on the main page.
//
// Each pin is the main map's pin (the category glyph on the severity colour of
// main.css, 44px), in list order, so Tab walks them in that order. A count
// badge sits on it when the list counts something. Pins at one spot are moved
// apart on the screen, never on the map, so each stays tappable at every zoom.
// The one line label is a tooltip on hover and focus and the pin's name.
// Click, tap, Enter or Space calls onOpen with the pin's id.
//
// SECURITY: every word reaches the page through Pinalert.setText, and the
// tooltip and the pin take elements, never markup strings.

window.PinalertModMap = (function () {
  'use strict';

  var LEAFLET_CSS = { href: 'https://unpkg.com/leaflet@1.9.4/dist/leaflet.css', sri: 'sha256-p4NxAoJBhIIN+hmNHrzRCf9tD/miZyoHS5obTRR9BMY=' };
  var MAPLIBRE_CSS = { href: 'https://unpkg.com/maplibre-gl@5.24.0/dist/maplibre-gl.css', sri: 'sha256-qx5w1Z7EBGW65+cDDaLzzPKBM/1QLmK9WY7vut/XpzI=' };
  var LEAFLET_JS = { src: 'https://unpkg.com/leaflet@1.9.4/dist/leaflet.js', sri: 'sha256-20nQCchB9co0qIjJZRGuk2/Z9VM+kNiyxNV1lvTlZBo=' };
  var MAPLIBRE_JS = { src: 'https://unpkg.com/maplibre-gl@5.24.0/dist/maplibre-gl.js', sri: 'sha256-RamwepGJzlYFTGIKlHzPQeKR5YyV6bYVM7dAqqZe5cs=' };
  var BRIDGE_JS = { src: 'https://unpkg.com/@maplibre/maplibre-gl-leaflet@0.1.4/leaflet-maplibre-gl.js', sri: 'sha256-Hmz4yz61/ZCYeaob82o4P7UGyaWy27+rq85lopTdH8s=' };

  // PIN is the main map's pin box; a pin at a spot another pin already holds
  // moves SPREAD pixels out, six to a ring.
  var PIN = 44;
  var HALF = PIN / 2;
  var SPREAD = 36;
  var PER_RING = 6;
  // FIT_PADDING keeps every pin clear of the map's edge; FIT_MAX_ZOOM stops one
  // pin from zooming the map to the last level.
  var FIT_PADDING = 48;
  var FIT_MAX_ZOOM = 16;
  // Z_STEP parts the stacking of one pin from the next in the list. Leaflet
  // adds a pin's own y pixel to it, and pins that overlap are under 1000
  // pixels apart, so list order always wins.
  var Z_STEP = 1000;

  // state is 'idle', 'loading' or 'ready'. waiting holds the last show call
  // made while the scripts load, so only the newest draws.
  var state = 'idle';
  var waiting = null;
  var map = null;
  var markers = [];
  var shownKey = '';

  function mediaMatches(query) {
    return !!(window.matchMedia && window.matchMedia(query).matches);
  }

  function addStyle(sheet) {
    var link = document.createElement('link');
    link.rel = 'stylesheet';
    link.integrity = sheet.sri;
    link.crossOrigin = 'anonymous';
    link.href = sheet.href;
    document.head.appendChild(link);
  }

  // addScript loads one script in order and calls done(true) once it ran or
  // done(false) when it failed.
  function addScript(lib, done) {
    var js = document.createElement('script');
    js.async = false;
    js.integrity = lib.sri;
    js.crossOrigin = 'anonymous';
    js.onload = function () { done(true); };
    js.onerror = function () { done(false); };
    js.src = lib.src;
    document.head.appendChild(js);
  }

  // load fetches what is not on the page yet, Leaflet first, then MapLibre,
  // then the bridge, which needs both. done(true) once Leaflet is there.
  function load(done) {
    var need = typeof window.L === 'undefined' || typeof window.L.map !== 'function';
    if (need) {
      addStyle(LEAFLET_CSS);
      addStyle(MAPLIBRE_CSS);
    }
    function bridge() {
      if (typeof window.L.maplibreGL === 'function' || typeof window.maplibregl === 'undefined') {
        done(true);
        return;
      }
      addScript(BRIDGE_JS, function () { done(true); });
    }
    function maplibre() {
      if (typeof window.maplibregl !== 'undefined') {
        bridge();
        return;
      }
      addScript(MAPLIBRE_JS, function () { bridge(); });
    }
    if (!need) {
      maplibre();
      return;
    }
    addScript(LEAFLET_JS, function (ok) {
      if (!ok || typeof window.L === 'undefined') {
        done(false);
        return;
      }
      maplibre();
    });
  }

  // hasVectorBasemap is map.js's probe: both globals and a WebGL2 context.
  function hasVectorBasemap() {
    if (typeof L.maplibreGL !== 'function') {
      return false;
    }
    if (typeof maplibregl === 'undefined') {
      return false;
    }
    try {
      return !!document.createElement('canvas').getContext('webgl2');
    } catch (e) {
      return false;
    }
  }

  // makeMap builds the one map, with the main page's options and basemap.
  function makeMap(canvas, reduced) {
    map = L.map(canvas, {
      maxBounds: [[180, -Infinity], [-180, Infinity]],
      maxBoundsViscosity: 1,
      minZoom: 1,
      maxZoom: 19,
      fadeAnimation: !reduced,
      markerZoomAnimation: !reduced,
      zoomAnimation: !reduced
    });
    if (hasVectorBasemap()) {
      L.maplibreGL({
        style: 'https://tiles.openfreemap.org/styles/liberty',
        attributionControl: {
          customAttribution:
            '<a href="https://openfreemap.org" target="_blank" rel="noopener">OpenFreeMap</a> ' +
            '<a href="https://www.openmaptiles.org/" target="_blank" rel="noopener">&copy; OpenMapTiles</a> ' +
            'Data from <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap</a>'
        }
      }).addTo(map);
    } else {
      var rasterLayer = L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
        maxZoom: 19,
        detectRetina: true,
        attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
      });
      rasterLayer.addTo(map);
      // The fallback layer's own maximum, as map.js re-derives it.
      map.setMaxZoom(rasterLayer.options.maxZoom);
    }
  }

  // offsets gives each pin its shift in pixels: the first pin at a spot sits
  // on it, the next six round it, the next twelve a ring further out.
  function offsets(pins) {
    var seen = {};
    return pins.map(function (pin) {
      var key = pin.lat.toFixed(6) + ',' + pin.lon.toFixed(6);
      var k = seen[key] || 0;
      seen[key] = k + 1;
      if (k === 0) {
        return { x: 0, y: 0 };
      }
      var ring = 1;
      var first = 1;
      while (k >= first + PER_RING * ring) {
        first += PER_RING * ring;
        ring += 1;
      }
      var angle = (2 * Math.PI * (k - first)) / (PER_RING * ring) - Math.PI / 2;
      return { x: Math.round(Math.cos(angle) * SPREAD * ring), y: Math.round(Math.sin(angle) * SPREAD * ring) };
    });
  }

  // buildBadge is map.js's buildBadgeElement for a fresh report, with the
  // count badge of the list on it. An approximate place (a cell centre) takes
  // the dashed edge of mod-map__badge--approximate.
  function buildBadge(pin) {
    var badge = document.createElement('span');
    badge.className = 'icon-badge icon-badge--pin ' + Pinalert.severityClass(pin) + ' age-fresh mod-map__badge' +
      (pin.approximate === true ? ' mod-map__badge--approximate' : '');
    var glyph = document.createElement('span');
    glyph.className = Pinalert.iconClass(pin.category);
    glyph.setAttribute('aria-hidden', 'true');
    badge.appendChild(glyph);
    if (pin.count > 0) {
      var count = document.createElement('span');
      count.className = 'mod-map__count';
      count.setAttribute('aria-hidden', 'true');
      Pinalert.setText(count, String(pin.count));
      badge.appendChild(count);
    }
    return badge;
  }

  function clearMarkers() {
    markers.forEach(function (m) {
      map.removeLayer(m.marker);
    });
    markers = [];
  }

  // addPin puts the pin at rank (0 is the first of total) on the map with its
  // name, its label and its keys. Leaflet makes a marker's element only once
  // the map has a view, so the name and the keys go on in the marker's add
  // event, never straight after addTo (review, 2026-12-02: the first draw
  // after a load had unnamed pins that Enter did not open). The first in the
  // list is drawn on top of pins near it, and a hovered pin over all.
  function addPin(pin, off, onOpen, reduced, rank, total) {
    var icon = L.divIcon({
      html: buildBadge(pin),
      className: 'mod-map__pin',
      iconSize: [PIN, PIN],
      iconAnchor: [HALF - off.x, HALF - off.y],
      tooltipAnchor: [off.x, off.y - HALF]
    });
    var marker = L.marker([pin.lat, pin.lon], {
      icon: icon,
      keyboard: true,
      riseOnHover: true,
      riseOffset: (total + 1) * Z_STEP,
      zIndexOffset: (total - rank) * Z_STEP,
      autoPanOnFocus: !reduced
    });
    marker.on('add', function () {
      var el = marker.getElement();
      if (!el || el.getAttribute('data-mod-map-pin') !== null) {
        return;
      }
      el.setAttribute('aria-label', pin.label);
      el.setAttribute('data-mod-map-pin', String(pin.id));
      el.addEventListener('keydown', function (evt) {
        if (evt.key === 'Enter' || evt.key === ' ') {
          evt.preventDefault();
          onOpen(pin.id);
        }
      });
      el.addEventListener('focus', function () { marker.openTooltip(); });
      el.addEventListener('blur', function () { marker.closeTooltip(); });
    });
    marker.addTo(map);
    var tip = document.createElement('span');
    Pinalert.setText(tip, pin.label);
    marker.bindTooltip(tip, { direction: 'top', className: 'mod-map__tip', opacity: 1 });
    marker.on('click', function () {
      onOpen(pin.id);
    });
    markers.push({ id: String(pin.id), marker: marker });
  }

  // draw puts the pins on the map. The map fits them, with no animation, when
  // the set of pins differs from the one shown; the same set keeps the view
  // the moderator left (Back from an item, a refresh).
  function draw(job) {
    var reduced = mediaMatches('(prefers-reduced-motion: reduce)');
    if (!map) {
      makeMap(job.canvas, reduced);
    } else {
      map.invalidateSize({ animate: false, pan: false });
    }
    clearMarkers();
    // The view is set before any pin goes on, so a new map is loaded and each
    // pin is on it at once.
    if (job.key !== shownKey && job.pins.length > 0) {
      shownKey = job.key;
      map.fitBounds(L.latLngBounds(job.pins.map(function (pin) { return [pin.lat, pin.lon]; })),
        { padding: [FIT_PADDING, FIT_PADDING], maxZoom: FIT_MAX_ZOOM, animate: false });
    }
    var shift = offsets(job.pins);
    job.pins.forEach(function (pin, i) {
      addPin(pin, shift[i], job.onOpen, reduced, i, job.pins.length);
    });
    job.onState('ready');
  }

  // show draws pins (each { id, lat, lon, category, severity, count,
  // approximate, label })
  // in canvas, which must be in view. key names the set (its part and ids).
  // onOpen(id) is called when a pin is opened, onState('loading' | 'ready' |
  // 'failed') as the map gets there. A failed load is tried again on the next
  // show.
  function show(canvas, pins, key, onOpen, onState) {
    var job = { canvas: canvas, pins: pins, key: key, onOpen: onOpen, onState: onState };
    if (state === 'ready') {
      draw(job);
      return;
    }
    waiting = job;
    if (state === 'loading') {
      return;
    }
    state = 'loading';
    onState('loading');
    load(function (ok) {
      var next = waiting;
      waiting = null;
      if (!ok) {
        state = 'idle';
        if (next) {
          next.onState('failed');
        }
        return;
      }
      state = 'ready';
      if (next) {
        draw(next);
      }
    });
  }

  // focusPin puts focus on the pin of id and answers whether there was one.
  function focusPin(id) {
    for (var i = 0; i < markers.length; i += 1) {
      var el = markers[i].id === String(id) ? markers[i].marker.getElement() : null;
      if (el) {
        el.focus();
        return true;
      }
    }
    return false;
  }

  // hide drops a show still waiting for the scripts and closes any label.
  function hide() {
    waiting = null;
    markers.forEach(function (m) {
      m.marker.closeTooltip();
    });
  }

  return { show: show, focusPin: focusPin, hide: hide };
}());
