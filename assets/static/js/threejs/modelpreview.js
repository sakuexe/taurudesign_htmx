import * as THREE from 'three';
import { STLLoader } from 'three/addons/loaders/STLLoader.js'
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';

import { centerModelRotation } from './modelutils.js';
import { setNotification } from './notifications.js';

/** @type {HTMLElement | null}*/
const threejsElement = document.querySelector("#threejs-model-preview")
if (!threejsElement) throw new Error("element with id #threejs-model-preview not found")

const scene = new THREE.Scene();
const camera = new THREE.PerspectiveCamera(75, threejsElement.clientWidth / threejsElement.clientHeight, 0.1, 1000);
camera.position.y = 3;
camera.position.z = 5;

const renderer = new THREE.WebGLRenderer();
renderer.setClearAlpha(0); // make the background transparent
renderer.setSize(threejsElement.clientWidth, threejsElement.clientHeight);
renderer.shadowMap.enabled = true;
renderer.shadowMap.type = THREE.PCFSoftShadowMap;
renderer.setAnimationLoop(animate);

threejsElement?.appendChild(renderer.domElement);
// const controls = new OrbitControls(camera, renderer.domElement);

// scene.fog = new THREE.Fog(0x72645b, 2, 15);

// Load a texture
const textureLoader = new THREE.TextureLoader();
const groundTexture = textureLoader.load('/static/models/templategrid.png');
groundTexture.wrapS = THREE.RepeatWrapping;
groundTexture.wrapT = THREE.RepeatWrapping;
groundTexture.repeat.set(4, 4); // Adjust tiling as needed

// Ground with texture
const plane = new THREE.Mesh(
  new THREE.PlaneGeometry(50, 50),
  new THREE.MeshPhongMaterial({
    map: groundTexture,
    specular: 0x474747
  })
);
plane.rotation.x = - Math.PI / 2;
plane.position.y = -2;
plane.receiveShadow = true;

scene.add(plane);

// lights
setLights();

// timing with clock (for delta time)
const clock = new THREE.Clock(true);

const modelMaterial = new THREE.MeshPhongMaterial({
  color: threejsElement.dataset?.modelColor ?? 0xcf6b67,
  opacity: 1.0,
  flatShading: false,
})

/**@type {THREE.Mesh<any, THREE.MeshPhongMaterial, THREE.Object3DEventMap>}*/
let model;

const loader = new STLLoader()
if (!threejsElement.dataset.modelUrl) throw new Error(`data-model-url was not set for .threejs-container`);
loader.load(
  threejsElement.dataset.modelUrl,
  function(geometry) {
    setNotification("");

    model = new THREE.Mesh(geometry, modelMaterial)
    centerModelRotation(model);

    model.position.set( 0.136, 0, - 0.6 );
    model.rotation.set( - Math.PI / 2, 0.3, 0 );
    model.scale.set( 0.25, 0.25, 0.25 );

    model.castShadow = true;
    model.receiveShadow = true;

    scene.add( model );
    camera.lookAt(model.position);
  },
  (xhr) => {
    const loadedPercentage = (xhr.loaded / xhr.total) * 100;
    setNotification(`3D malli latautuu (${loadedPercentage} %)`);
  },
  (error) => {
    console.error(error)
    setNotification(`Virhe 3D mallin latauksen aikana...`);
  }
)

let angle = 0;
function animate() {
  // if (model) {
  //   model.rotation.z += - (Math.PI / 10) * clock.getDelta();
  // }

  angle += 0.1 * clock.getDelta(); // Rotation speed
  const radius = 5;
  camera.position.x = Math.cos(angle) * radius;
  camera.position.z = Math.sin(angle) * radius;
  camera.lookAt(new THREE.Vector3(0, 0, 0));

  renderer.render(scene, camera);
}

window.addEventListener('resize', onWindowResize, false);
function onWindowResize() {
  if (!threejsElement) throw new Error("could not find the threejs element for model preview");
  camera.aspect = threejsElement.clientWidth / threejsElement.clientHeight;
  camera.updateProjectionMatrix();
  renderer.setSize(threejsElement.clientWidth, threejsElement.clientHeight);
}

function setLights() {
  /** @type {THREE.AmbientLight} */
  const ambientLigth = new THREE.AmbientLight(0xdedede, 0.2);
  scene.add(ambientLigth);

  /** @type {THREE.DirectionalLight} */
  const directionalLight = new THREE.DirectionalLight(0xdbc5a9, 0.8);
  directionalLight.position.set(-2, 4, -2)
  directionalLight.castShadow = true;
  directionalLight.shadow.radius = 2;
  scene.add(directionalLight);

  const bottomLight = new THREE.DirectionalLight(0xffffff, 0.8);
  bottomLight.position.set(4, -5, 0.2)
  scene.add(bottomLight);
  // const bottomHelper = new THREE.DirectionalLightHelper( bottomLight, 5 );
  // scene.add( bottomHelper );
}

