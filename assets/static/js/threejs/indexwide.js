import * as THREE from 'three';
import { STLLoader } from 'three/addons/loaders/STLLoader.js'
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';

import { centerModelRotation } from './modelutils.js';

/** @type {HTMLElement | null}*/
const threejsElement = document.querySelector("#threejs-index-wide")
if (!threejsElement) throw new Error("element with id #threejs-index-wide not found")

const scene = new THREE.Scene();
const camera = new THREE.PerspectiveCamera(75, threejsElement.clientWidth / threejsElement.clientHeight, 0.1, 1000);
camera.position.setY(2);

const renderer = new THREE.WebGLRenderer();
renderer.setClearAlpha(0); // make the background transparent
renderer.setSize(threejsElement.clientWidth, threejsElement.clientHeight);
renderer.setAnimationLoop(animate);

threejsElement?.appendChild(renderer.domElement);

const geometry = new THREE.BoxGeometry(1, 1, 1);
const material = new THREE.MeshLambertMaterial({ color: 0x00ff00 });
const cube = new THREE.Mesh(geometry, material);
cube.position.x = -5;
scene.add(cube);

// const controls = new OrbitControls( camera, renderer.domElement );

camera.position.z = 5;
camera.position.y = 10;

// lights
setLights();

// timing with clock (for delta time)
const clock = new THREE.Clock(true);

const modelMaterial = new THREE.MeshLambertMaterial({
  color: 0xded6d5,
  opacity: 1.0,
  flatShading: true,
})

/**@type {THREE.Mesh<any, THREE.MeshLambertMaterial, THREE.Object3DEventMap>}*/
let model;

const loader = new STLLoader()
loader.load(
  '/static/models/planetary_spinner.stl',
  function(geometry) {
    model = new THREE.Mesh(geometry, modelMaterial)
    model.scale.set(0.1, 0.1, 0.1);

    centerModelRotation(model);

    model.rotateY(90);
    model.rotateX(-3);
    model.rotateZ(45);
    scene.add(model)
    model.position.set(6, -20, -2)
  },
  (xhr) => {
    console.log((xhr.loaded / xhr.total) * 100 + '% loaded')
  },
  (error) => {
    console.log(error)
  }
)

function animate() {

  // cube.rotation.x += 0.5 * clock.getDelta();
  // cube.rotation.y += 0.5 * clock.getDelta();

  // if (model) {
  //   model.rotation.z += 500 * clock.getDelta();
  // }

  renderer.render(scene, camera);

}

document.body.onscroll = () => {
  const t = document.body.getBoundingClientRect().top;
  const movement = t * 0.0005;
  camera.position.y = movement;
}

window.addEventListener('resize', onWindowResize, false);
function onWindowResize() {
  camera.aspect = window.innerWidth / window.innerHeight;
  camera.updateProjectionMatrix();
  renderer.setSize(window.innerWidth, window.innerHeight);
}

function setLights() {
  /** @type {THREE.AmbientLight} */
  const ambientLigth = new THREE.AmbientLight(0xdedede, 0.25);
  scene.add(ambientLigth);

  /** @type {THREE.DirectionalLight} */
  const directionalLight = new THREE.DirectionalLight(0xdbc5a9, 0.8);
  directionalLight.position.set(-3, 4, 6)
  scene.add(directionalLight);
  // const helper = new THREE.DirectionalLightHelper( directionalLight, 5 );
  // scene.add( helper );

  const bottomLight = new THREE.DirectionalLight(0xffffff, 0.8);
  bottomLight.position.set(4, -5, 0.2)
  scene.add(bottomLight);
  // const bottomHelper = new THREE.DirectionalLightHelper( bottomLight, 5 );
  // scene.add( bottomHelper );
}

