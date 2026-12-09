const PACKAGE_PREFIX = 'm3tal-plugin-';

// Plugin installs are keyed by the plugin's canonical identity (the manifest
// metadata.name), which is also the package name without its prefix. A catalog
// mode id can be shorter: the Mesh catalog's "node" mode targets the
// "mesh-node" plugin through "m3tal-plugin-mesh-node". The modal destination
// and the install request must use this name so they agree with the package
// payload instead of installing to an unrelated "node" directory.
export function pluginTargetName(packageName) {
  if (typeof packageName !== 'string' || !packageName.startsWith(PACKAGE_PREFIX)) {
    return '';
  }
  return packageName.slice(PACKAGE_PREFIX.length);
}

// installTargetMatches reports whether a discovered plugin (by manifest name)
// is the plugin a catalog mode installs. This keeps the card's installed state
// aligned with the same identity used by the install modal.
export function installTargetMatches(pluginName, mode) {
  const targetName = pluginTargetName(mode?.package_name);
  if (!pluginName || !targetName) return false;
  const clean = pluginName.replace(/^m3tal-/, '');
  return pluginName === targetName || clean === targetName;
}

// modeUsesItemPackage reports whether a mode installs the catalog item's own
// package. The backend's item.status refers to that package, so it is only a
// valid installed-state fallback for this mode (the Mesh viewer, not Node).
export function modeUsesItemPackage(item, mode) {
  if (!mode?.package_name) return true;
  return mode.package_name === (item?.package_name || '');
}

// modeHasDeb reports whether the active mode has a package archive. A mode
// installing a different package must not inherit the item's availability.
export function modeHasDeb(item, mode) {
  if (!mode) return Boolean(item?.has_deb || item?.deb_filename);
  return Boolean(mode.deb_filename ||
    (modeUsesItemPackage(item, mode) && (item?.has_deb || item?.deb_filename)));
}

// catalogTargetMatches matches a discovered plugin to a catalog card. A mode
// is matched by the plugin identity it installs; an item without modes keeps
// matching by its catalog name and process name.
export function catalogTargetMatches(pluginName, item, mode) {
  if (!pluginName) return false;
  if (mode) return installTargetMatches(pluginName, mode);
  const cleanPlugin = pluginName.replace(/^m3tal-/, '');
  const cleanItem = (item?.name || '').replace(/^m3tal-/, '');
  const cleanProcess = (item?.process_name || item?.processName || '').replace(/^m3tal-/, '');
  return pluginName === item?.name || cleanPlugin === cleanItem || cleanPlugin === cleanProcess;
}

// catalogEntryForPlugin finds the catalog item and the mode that installed a
// plugin. A mode can own a different package than its card (the Mesh card's
// Node mode owns mesh-node), so mode packages are checked before card names.
// Returns { item, mode } or null. The mode is null for an item without modes.
export function catalogEntryForPlugin(items, pluginName) {
  if (!pluginName || !Array.isArray(items)) return null;
  for (const item of items) {
    for (const mode of item?.modes || []) {
      if (installTargetMatches(pluginName, mode)) {
        return { item, mode };
      }
    }
  }
  for (const item of items) {
    if (catalogTargetMatches(pluginName, item, null)) {
      return { item, mode: null };
    }
  }
  return null;
}

// modeInstallTarget builds the install modal target for a catalog mode. The
// modal's destination directory, package archive, version and install API
// request all come from this one object, so they cannot drift apart when a
// mode id differs from the plugin it installs.
export function modeInstallTarget(item, mode) {
  const itemPackage = item?.package_name || '';
  const packageName = mode?.package_name || itemPackage;
  // The item archive belongs to the item's package. Reuse it only when the
  // mode does not switch to a different package (Node uses its own archive).
  const packageMatchesItem = !mode?.package_name || mode.package_name === itemPackage;
  const name = pluginTargetName(packageName) || item?.name || '';
  const debFilename = mode?.deb_filename ||
    (packageMatchesItem && item?.deb_filename) ||
    (packageName ? `${packageName}.deb` : '');
  // A mode installing a different package must not borrow the item's version
  // when its own package has no known version.
  const version = mode
    ? (mode.version || (packageMatchesItem ? item?.version || '' : ''))
    : (item?.version || '');
  const title = mode
    ? `${item?.title || item?.name || ''} (${mode.label || mode.id || ''})`
    : (item?.title || item?.name || '');

  return {
    name,
    package_name: packageName,
    version,
    deb_filename: debFilename,
    title,
    installMode: mode || null,
  };
}
