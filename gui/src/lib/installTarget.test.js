import assert from 'node:assert/strict';
import test from 'node:test';

import {
  catalogEntryForPlugin,
  catalogTargetMatches,
  installTargetMatches,
  modeHasDeb,
  modeInstallTarget,
  modeUsesItemPackage,
  pluginTargetName,
} from './installTarget.js';

const meshItem = {
  name: 'mesh',
  title: 'Mesh Fleet',
  process_name: 'm3tal-mesh',
  package_name: 'm3tal-plugin-mesh',
  deb_filename: 'm3tal-plugin-mesh_0.8.2_amd64.deb',
  version: '0.8.2',
};

const nodeMode = {
  id: 'node',
  label: 'Node',
  package_name: 'm3tal-plugin-mesh-node',
  process_name: 'm3tal-mesh-node',
  version: '0.5.2',
  deb_filename: 'm3tal-plugin-mesh-node_0.5.2_amd64.deb',
};

test('mesh Node mode targets the mesh-node plugin in the install modal', () => {
  // Regression: the mode id is "node", which used to become the install name,
  // destination directory, archive name and version. All must be mesh-node.
  const target = modeInstallTarget(meshItem, nodeMode);

  assert.equal(target.name, 'mesh-node');
  assert.equal(target.package_name, 'm3tal-plugin-mesh-node');
  assert.equal(target.deb_filename, 'm3tal-plugin-mesh-node_0.5.2_amd64.deb');
  assert.equal(target.version, '0.5.2');
  assert.equal(target.title, 'Mesh Fleet (Node)');
  assert.equal(target.installMode, nodeMode);
  assert.notEqual(target.deb_filename, meshItem.deb_filename);
});

test('mode version metadata is used even without a versioned archive name', () => {
  const target = modeInstallTarget(meshItem, {
    ...nodeMode,
    deb_filename: 'm3tal-plugin-mesh-node.deb',
  });
  assert.equal(target.version, '0.5.2');
});

test('mesh Viewer mode keeps the mesh package and its versioned archive', () => {
  const target = modeInstallTarget(meshItem, {
    id: 'mesh',
    label: 'Mesh',
    package_name: 'm3tal-plugin-mesh',
  });
  assert.equal(target.name, 'mesh');
  assert.equal(target.package_name, 'm3tal-plugin-mesh');
  assert.equal(target.deb_filename, 'm3tal-plugin-mesh_0.8.2_amd64.deb');
  assert.equal(target.version, '0.8.2');
  assert.equal(target.title, 'Mesh Fleet (Mesh)');
});

test('a mode without a package falls back to the catalog item', () => {
  const target = modeInstallTarget(meshItem, { id: 'node', label: 'Node' });
  assert.equal(target.name, 'mesh');
  assert.equal(target.package_name, 'm3tal-plugin-mesh');
  assert.equal(target.deb_filename, 'm3tal-plugin-mesh_0.8.2_amd64.deb');
  assert.equal(target.version, '0.8.2');
});

test('a mode with a different package does not borrow the item version', () => {
  // Regression: an unknown mesh-node version must not display the Mesh
  // viewer's version, which could also offer a bogus update.
  const target = modeInstallTarget(meshItem, {
    id: 'node',
    label: 'Node',
    package_name: 'm3tal-plugin-mesh-node',
  });
  assert.equal(target.version, '');
  assert.equal(target.deb_filename, 'm3tal-plugin-mesh-node.deb');
});

test('installed mesh-node manifests match the Node mode target', () => {
  // The discovered manifest name, with or without the m3tal- prefix, must
  // count as the installed Node mode so the card stops offering Install.
  assert.equal(installTargetMatches('mesh-node', nodeMode), true);
  assert.equal(installTargetMatches('m3tal-mesh-node', nodeMode), true);
  assert.equal(installTargetMatches('mesh', nodeMode), false);
  assert.equal(installTargetMatches('', nodeMode), false);
});

test('Mesh viewer and Node installs do not satisfy each other', () => {
  const meshMode = { id: 'mesh', label: 'Mesh', package_name: 'm3tal-plugin-mesh' };
  assert.equal(installTargetMatches('mesh', meshMode), true);
  assert.equal(installTargetMatches('m3tal-mesh', meshMode), true);
  assert.equal(installTargetMatches('mesh-node', meshMode), false);
  assert.equal(installTargetMatches('m3tal-mesh-node', meshMode), false);
});

test('catalog matching follows the selected mode', () => {
  assert.equal(catalogTargetMatches('mesh', meshItem, null), true);
  assert.equal(catalogTargetMatches('m3tal-mesh', meshItem, null), true);
  assert.equal(catalogTargetMatches('mesh-node', meshItem, null), false);
  assert.equal(catalogTargetMatches('mesh-node', meshItem, nodeMode), true);
  assert.equal(catalogTargetMatches('m3tal-mesh-node', meshItem, nodeMode), true);
  assert.equal(catalogTargetMatches('mesh', meshItem, nodeMode), false);
  assert.equal(catalogTargetMatches('', meshItem, nodeMode), false);
});

test('catalog installed status only applies to the item package mode', () => {
  assert.equal(modeUsesItemPackage(meshItem, null), true);
  assert.equal(modeUsesItemPackage(meshItem, { id: 'mesh', package_name: 'm3tal-plugin-mesh' }), true);
  assert.equal(modeUsesItemPackage(meshItem, nodeMode), false);
});

test('mode availability follows the mode package', () => {
  assert.equal(modeHasDeb(meshItem, null), true);
  assert.equal(modeHasDeb({ ...meshItem, has_deb: false, deb_filename: '' }, null), false);
  assert.equal(modeHasDeb(meshItem, { id: 'mesh', package_name: 'm3tal-plugin-mesh' }), true);
  assert.equal(modeHasDeb({ ...meshItem, has_deb: false, deb_filename: '' }, { id: 'mesh', package_name: 'm3tal-plugin-mesh' }), false);
  assert.equal(modeHasDeb(meshItem, { id: 'node', package_name: 'm3tal-plugin-mesh-node' }), false);
  assert.equal(modeHasDeb(meshItem, {
    id: 'node',
    package_name: 'm3tal-plugin-mesh-node',
    deb_filename: 'm3tal-plugin-mesh-node_0.5.2_amd64.deb',
  }), true);
});

test('an installed Node plugin finds the Mesh card Node mode', () => {
  const meshCard = { ...meshItem, modes: [
    { id: 'mesh', label: 'Mesh', package_name: 'm3tal-plugin-mesh', process_name: 'm3tal-mesh' },
    nodeMode,
  ] };
  const entry = catalogEntryForPlugin([meshCard], 'mesh-node');
  assert.equal(entry?.item, meshCard);
  assert.equal(entry?.mode?.id, 'node');
  // The update target must stay on the Node package even if the card had a
  // different mode selected on the catalog tab.
  const target = modeInstallTarget(entry.item, entry.mode);
  assert.equal(target.name, 'mesh-node');
  assert.equal(target.package_name, 'm3tal-plugin-mesh-node');
  assert.equal(target.installMode.id, 'node');
  assert.equal(catalogEntryForPlugin([meshCard], 'm3tal-mesh-node')?.mode?.id, 'node');
});

test('an installed viewer finds the viewer mode, not the Node mode', () => {
  const meshCard = { ...meshItem, modes: [
    { id: 'mesh', label: 'Mesh', package_name: 'm3tal-plugin-mesh', process_name: 'm3tal-mesh' },
    nodeMode,
  ] };
  const entry = catalogEntryForPlugin([meshCard], 'mesh');
  assert.equal(entry?.item, meshCard);
  assert.equal(entry?.mode?.id, 'mesh');
  assert.equal(modeInstallTarget(entry.item, entry.mode).package_name, 'm3tal-plugin-mesh');
  assert.equal(catalogEntryForPlugin([meshCard], 'm3tal-mesh')?.mode?.id, 'mesh');
  assert.equal(catalogEntryForPlugin([meshCard], ''), null);
  assert.equal(catalogEntryForPlugin([meshCard], 'unknown'), null);
});

test('unrecognized package names do not invent an install target', () => {
  assert.equal(pluginTargetName(''), '');
  assert.equal(pluginTargetName('mesh-node'), '');
  assert.equal(pluginTargetName(undefined), '');
});
