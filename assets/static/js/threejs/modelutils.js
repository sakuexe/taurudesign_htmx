import * as THREE from 'three';

/**
 * @param {THREE.Mesh<any, THREE.MeshPhongMaterial, THREE.Object3DEventMap>} model 
 */
export function centerModelRotation(model) {
  // center the object's center
  var center = new THREE.Vector3();
  model.geometry.computeBoundingBox();
  model.geometry.boundingBox.getCenter(center);
  model.geometry.center();
  model.position.copy(center);
}
