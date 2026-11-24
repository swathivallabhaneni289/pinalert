// modal.js: the main page's Leaflet location picker for the shared report
// form (report-form.js, plan 04-10).
//
// The form logic lives in report-form.js and reads location only through a
// small interface. This file is the Leaflet implementation of that interface.
// It keeps the pieces that need a map: the modal map, the one draggable
// marker, tap to place in every location state, the coordinate readout, the
// main form's one missing location sentence and the main form's rule of
// showing the server's own search failure message, or the fallback below
// when the server sent none. It then mounts the form and opens it from the
// openers: every element carrying data-open-report (the Report item of the
// phone bottom bar and the Post a report link of the laptop top bar, Phase 3.4
// D-10), and once on load when the address carries post=1.
//
// SECURITY (T-01-03, T-07-03): every string that reaches the DOM here is
// inserted as text content, never assembled into markup for the browser to
// parse. The coordinate readout goes through Pinalert.setText like every
// other string, so third party place text stays inert.
(function () {
  'use strict';

  var modal = document.getElementById('report-modal');
  var coordReadout = document.getElementById('coord-readout');
  var locationNotice = document.getElementById('location-notice');
  var modalMapEl = document.getElementById('modal-map');

  if (!modal) {
    return;
  }

  var panel = modal.querySelector('.modal-panel');

  var modalMap = null;
  var modalMarker = null;
  // The hooks the form hands to start, kept so a pin move can mark the form
  // touched.
  var touchHooks = null;

  // Same zoom initLocation's GPS success callback uses, so a searched
  // location and a GPS location arrive at identical map state.
  var SEARCH_RESULT_ZOOM = 16;
  // Byte identical to geocodeUnavailableMessage in
  // internal/api/handlers/geocode.go, on purpose, so the visitor reads one
  // wording whether the failure came from upstream or from this browser's
  // own fetch.
  var SEARCH_UNAVAILABLE_MESSAGE = 'Search unavailable, try tapping the map instead.';

  // markFormTouched tells the form a pin move counts as an edit.
  function markFormTouched() {
    if (touchHooks && typeof touchHooks.markTouched === 'function') {
      touchHooks.markTouched();
    }
  }

  // The line under the map (Phase 3.4, UI-SPEC Surface 5b): its bold part
  // reads "Near {Place}." when the pin came from a picked search result, and
  // "Pin at {lat}, {lon}." when it was dragged, tapped or placed by the device.
  // No lookup of an area name is built here; Phase 3.3 improves the line.
  var nearPlace = document.getElementById('near-place');

  function setNearLine(text) {
    if (nearPlace) {
      Pinalert.setText(nearPlace, text);
    }
  }

  // updateCoordReadout writes the built readout, and the bold part of the line
  // under the map from it, or from the short place name when one is given.
  function updateCoordReadout(lat, lon, placeName) {
    var readout = lat.toFixed(5) + ', ' + lon.toFixed(5);
    Pinalert.setText(coordReadout, readout);
    setNearLine(placeName ? 'Near ' + placeName + '.' : 'Pin at ' + readout + '.');
  }

  function placeMarker(lat, lon, placeName) {
    if (modalMarker) {
      modalMap.removeLayer(modalMarker);
    }
    modalMarker = L.marker([lat, lon], { draggable: true }).addTo(modalMap);
    modalMarker.on('dragend', function () {
      markFormTouched();
      var pos = modalMarker.getLatLng();
      updateCoordReadout(pos.lat, pos.lng);
    });
    updateCoordReadout(lat, lon, placeName);
  }

  // placeMarkerAtTap moves the pin to the tapped spot. It does what a drag
  // does: the form counts it as an edit and the readout shows the new place.
  // It runs whether location is on, off or denied (backlog 999.6, F1 in
  // 02-UAT.md). A tap on the pin itself never reaches the map, because a
  // Leaflet marker does not pass its own clicks on, and Leaflet sends no
  // click after the map or the pin was dragged.
  function placeMarkerAtTap(e) {
    markFormTouched();
    placeMarker(e.latlng.lat, e.latlng.lng);
  }

  // hasVectorBasemap reports whether this browser can render the
  // OpenFreeMap vector basemap through the MapLibre bridge: both vendor
  // globals must have loaded, and the browser must grant a WebGL2
  // rendering context, which is the version the renderer actually targets
  // — a WebGL1-only probe would let a device through that still cannot
  // paint. When any of that fails, the caller falls back to the raster
  // layer instead. A private copy of the primary map's own probe, by this
  // codebase's established convention of duplicating these small pieces
  // per file rather than sharing them.
  //
  // This probe is the only safety net for renderer failures in this file.
  // The vector construction below is deliberately NOT wrapped in a second
  // try/catch: Leaflet defers a layer's add hook until the map's first
  // view is set, so a renderer failure would throw asynchronously from
  // that later call, outside any try/catch placed around the construction
  // itself.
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

  // fixedPosition is the Demo page's pretend position, from data-fixed-lat and
  // data-fixed-lon on the page shell (and data-fixed-place for its name), or
  // null when the page has no such pair (every real page) or either half is not
  // a number.
  function fixedPosition() {
    var shell = document.getElementById('app-shell');
    if (!shell) {
      return null;
    }
    var lat = parseFloat(shell.getAttribute('data-fixed-lat'));
    var lon = parseFloat(shell.getAttribute('data-fixed-lon'));
    if (!isFinite(lat) || !isFinite(lon)) {
      return null;
    }
    // The Demo shell names the pretend place for the line under the map in
    // data-pretend-place (plan 05-17); data-fixed-place is its older name.
    var place = shell.getAttribute('data-pretend-place') || shell.getAttribute('data-fixed-place');
    return { lat: lat, lon: lon, place: typeof place === 'string' && place !== '' ? place : undefined };
  }

  // initLocation centres the modal's own Leaflet instance on the visitor's
  // GPS position at zoom 16 with a draggable marker (D-02). Submission is
  // never blocked on geolocation: a denied prompt during an emergency must
  // not become a dead end, so denial, timeout or an insecure context falls
  // back to the configured centre. A tap places or moves the pin in every
  // case; its handler is added once, when the map is built (IN-W10).
  function initLocation() {
    // Mirrors map.js's init() guard: if Leaflet's own script failed to
    // load, L is undefined and every call below would throw an uncaught
    // ReferenceError instead of degrading gracefully. Without Leaflet
    // there is no way to show a location picker at all, so bail out
    // before touching modalMap or scheduling the geolocation callback.
    if (typeof L === 'undefined') {
      return;
    }
    if (!modalMap) {
      // Same maintainer boilerplate and the same maxZoom correction as the
      // primary map, duplicated here per this file's own convention. No
      // deferral, no animation-frame wrapper, and no visibility check is
      // needed around the branch below: Leaflet's addLayer routes through
      // its own ready mechanism, so the vector layer's add hook does not
      // run until this map's first view is set, which happens inside the
      // async geolocation callback further down, by which point the modal
      // is already open and its container has real dimensions.
      modalMap = L.map(modalMapEl, {
        maxBounds: [[180, -Infinity], [-180, Infinity]],
        maxBoundsViscosity: 1,
        minZoom: 1,
        maxZoom: 19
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
        }).addTo(modalMap);
      } else {
        var rasterLayer = L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
          maxZoom: 19,
          detectRetina: true,
          attribution: '&copy; OpenStreetMap contributors'
        });
        rasterLayer.addTo(modalMap);
        // Re-derive the map's own maximum zoom from the fallback layer's
        // post-construction value — same reasoning as the primary map: a
        // high-density display can lower it below the map's fixed
        // ceiling above, and the grid layer renders no tiles beyond its
        // own maximum.
        modalMap.setMaxZoom(rasterLayer.options.maxZoom);
      }

      // Added here, once per map, so a tap moves the pin in every location
      // state and a reopen never stacks a second handler (IN-W10).
      modalMap.on('click', placeMarkerAtTap);
    }

    // The Demo's post window has no location notice (plan 05-17).
    if (locationNotice) {
      locationNotice.hidden = true;
    }

    // The Demo page (plan 05-13, D-05) carries one pretend position on its
    // shell. The pin starts there and the browser is never asked, so no
    // location prompt and no location notice appear in the Demo. The place name
    // on the page, when there is one, is the bold part of the line under the
    // map ("Near Singh Nagar."). A real page has no such pair and asks as before.
    var fixed = fixedPosition();
    if (fixed !== null) {
      if (!hasMarker()) {
        modalMap.setView([fixed.lat, fixed.lon], 16);
        placeMarker(fixed.lat, fixed.lon, fixed.place);
      }
      window.setTimeout(function () {
        modalMap.invalidateSize();
      }, 0);
      return;
    }

    var fallbackLat = Pinalert.config.fallbackLat;
    var fallbackLon = Pinalert.config.fallbackLon;

    if (navigator.geolocation) {
      navigator.geolocation.getCurrentPosition(
        function (pos) {
          // A place chosen before the position answered (a saved report's
          // location or a typed search result) is kept (D-20).
          if (hasMarker()) {
            return;
          }
          var lat = pos.coords.latitude;
          var lon = pos.coords.longitude;
          modalMap.setView([lat, lon], 16);
          placeMarker(lat, lon);
          window.setTimeout(function () {
            modalMap.invalidateSize();
          }, 0);
        },
        function () {
          if (hasMarker()) {
            return;
          }
          showLocationDenied(fallbackLat, fallbackLon);
        },
        { timeout: 8000 }
      );
    } else {
      showLocationDenied(fallbackLat, fallbackLon);
    }
  }

  function showLocationDenied(fallbackLat, fallbackLon) {
    if (locationNotice) {
      locationNotice.hidden = false;
    }
    modalMap.setView([fallbackLat, fallbackLon], 11);
    window.setTimeout(function () {
      modalMap.invalidateSize();
    }, 0);
  }

  // startLocation runs on every open of the form, after the dialog is shown.
  function startLocation(hooks) {
    touchHooks = hooks || null;
    initLocation();
  }

  // clearMarker is the form teardown hook: it removes the pin and clears the
  // coordinate readout.
  function clearMarker() {
    if (modalMarker) {
      modalMap.removeLayer(modalMarker);
      modalMarker = null;
    }
    Pinalert.setText(coordReadout, '');
    setNearLine('');
  }

  // currentPosition reports the pin position, or null when no pin is set.
  function currentPosition() {
    if (!modalMarker) {
      return null;
    }
    var pos = modalMarker.getLatLng();
    return { latitude: pos.lat, longitude: pos.lng };
  }

  function hasMarker() {
    return !!modalMarker;
  }

  // shortPlaceName is the picked result's own short name, else the first part
  // of its address, else an empty string (a saved report's place has none).
  function shortPlaceName(result) {
    if (typeof result.name === 'string' && result.name.trim() !== '') {
      return result.name.trim();
    }
    if (typeof result.displayName === 'string') {
      return result.displayName.split(',')[0].trim();
    }
    return '';
  }

  // chooseSearchResult is called by the form when a suggestion is tapped. It
  // calls the existing placeMarker and modalMap.setView, the same pair
  // initLocation's GPS success callback calls, so there is exactly one pin
  // placement code path in this file and no extra confirmation step between
  // the tap and the placement (D-03). The pin placeMarker creates is already
  // draggable with its own dragend handler, so it stays adjustable afterward
  // with no extra work.
  function chooseSearchResult(result) {
    placeMarker(result.lat, result.lon, shortPlaceName(result));
    modalMap.setView([result.lat, result.lon], SEARCH_RESULT_ZOOM);
  }

  // missingLocationMessage shows only when no pin is set, so it names a tap,
  // the way to make one, rather than a drag, which needs a pin already there.
  function missingLocationMessage() {
    return 'Set a location by searching, tapping the map, or allowing location access.';
  }

  function searchUnavailableMessage(serverMessage) {
    return serverMessage || SEARCH_UNAVAILABLE_MESSAGE;
  }

  var leafletLocation = {
    current: currentPosition,
    choose: chooseSearchResult,
    isSet: hasMarker,
    missingMessage: missingLocationMessage,
    searchFailureMessage: searchUnavailableMessage,
    start: startLocation,
    reset: clearMarker
  };

  // If the form script failed to load, the page keeps working without the
  // form, as initLocation's own missing library guard does for the map.
  if (!window.PinalertReportForm) {
    return;
  }

  window.PinalertReportForm.mount({
    backdrop: modal,
    form: panel,
    location: leafletLocation,
    variant: 'main'
  });

  var OPEN_ATTRIBUTE = 'data-open-report';
  var POST_PARAM = 'post';

  // openerFor finds the element carrying data-open-report that a click landed
  // in, or null. Walks up by hand so a click on the glyph or the label inside
  // the link still counts.
  function openerFor(target) {
    var node = target;
    while (node && node.nodeType === 1) {
      if (node.hasAttribute(OPEN_ATTRIBUTE)) {
        return node;
      }
      node = node.parentNode;
    }
    return null;
  }

  // plainPrimaryClick is true for an unmodified left click. A click with a
  // modifier key (open in a new tab, save the link) keeps its normal meaning.
  function plainPrimaryClick(e) {
    return e.button === 0 && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey;
  }

  // The openers are links to /?post=1, so they work without script. With the
  // report window on the page the click opens it in place, with the clicked
  // element as the opener so focus returns to it on close (D-02, D-10).
  document.addEventListener('click', function (e) {
    var opener = openerFor(e.target);
    if (!opener || e.defaultPrevented || !plainPrimaryClick(e)) {
      return;
    }
    e.preventDefault();
    window.PinalertReportForm.open({ opener: opener });
  });

  // shownOpener is the opener that takes part in layout at this size: the
  // other size's opener is display none.
  function shownOpener() {
    var openers = document.querySelectorAll('[' + OPEN_ATTRIBUTE + ']');
    for (var i = 0; i < openers.length; i += 1) {
      if (openers[i].getClientRects().length > 0) {
        return openers[i];
      }
    }
    return null;
  }

  // openFromAddress opens the window once when the address carries post=1 (the
  // link from any other place), then removes the parameter with replaceState,
  // so no history entry is added and a reload does not open it again. Only the
  // presence of the parameter is read (T-34-14); its value is never used. A
  // view only page (data-read-only, a moderator account, quick 261124-v8n)
  // drops the parameter and opens nothing, as the server refuses the post.
  function openFromAddress() {
    var url = new URL(window.location.href);
    if (!url.searchParams.has(POST_PARAM)) {
      return;
    }
    url.searchParams.delete(POST_PARAM);
    window.history.replaceState(window.history.state, '', url.pathname + url.search + url.hash);
    var root = document.documentElement;
    if (root && typeof root.hasAttribute === 'function' && root.hasAttribute('data-read-only')) {
      return;
    }
    window.PinalertReportForm.open({ opener: shownOpener() });
  }

  openFromAddress();
}());
