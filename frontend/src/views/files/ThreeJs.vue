<template>
  <div class="threejs-viewer" ref="container">
    <div v-if="loading" class="loading-overlay">
      <LoadingSpinner :size="isThumbnail ? 'small' : 'medium'" />
    </div>
    <div v-if="error" class="error-overlay">
      <div v-if="isThumbnail" class="error-icon">
        <i class="material-symbols">view_in_ar</i>
      </div>
      <div v-else class="error-content">
        <i class="material-symbols-outlined">error</i>
        <h3>{{ t("threejs.failedToLoad") }}</h3>
        <p>{{ error }}</p>
      </div>
    </div>
    <FloatingActionButton
      v-if="!isThumbnail"
      icon="settings"
      position="bottom-left"
      :auto-hide="false"
      @press="showControlsPrompt"
      :label="t('threejs.controls')"
    />
  </div>
</template>

<script>
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js';
import { OBJLoader } from 'three/addons/loaders/OBJLoader.js';
import { FBXLoader } from 'three/addons/loaders/FBXLoader.js';
import { STLLoader } from 'three/addons/loaders/STLLoader.js';
import { PLYLoader } from 'three/addons/loaders/PLYLoader.js';
import { ColladaLoader } from 'three/addons/loaders/ColladaLoader.js';
import { ThreeMFLoader } from 'three/addons/loaders/3MFLoader.js';
import { TDSLoader } from 'three/addons/loaders/TDSLoader.js';
import { USDZLoader } from 'three/addons/loaders/USDZLoader.js';
import { USDLoader } from 'three/addons/loaders/USDLoader.js';
import { AMFLoader } from 'three/addons/loaders/AMFLoader.js';
import { VRMLLoader } from 'three/addons/loaders/VRMLLoader.js';
import { VTKLoader } from 'three/addons/loaders/VTKLoader.js';
import { PCDLoader } from 'three/addons/loaders/PCDLoader.js';
import { XYZLoader } from 'three/addons/loaders/XYZLoader.js';
import { VOXLoader } from 'three/addons/loaders/VOXLoader.js';
import { KMZLoader } from 'three/addons/loaders/KMZLoader.js';

// Texture slots on three.js materials that hold a Texture needing disposal.
const TEXTURE_SLOTS = [
  'map', 'normalMap', 'roughnessMap', 'metalnessMap', 'emissiveMap',
  'aoMap', 'alphaMap', 'bumpMap', 'specularMap', 'envMap', 'displacementMap', 'lightMap',
];

const LOADERS = {
  gltf: GLTFLoader,
  glb: GLTFLoader,
  obj: OBJLoader,
  fbx: FBXLoader,
  stl: STLLoader,
  ply: PLYLoader,
  dae: ColladaLoader,
  '3mf': ThreeMFLoader,
  '3ds': TDSLoader,
  usdz: USDZLoader,
  usd: USDLoader,
  usda: USDLoader,
  usdc: USDLoader,
  amf: AMFLoader,
  vrml: VRMLLoader,
  wrl: VRMLLoader,
  vtk: VTKLoader,
  vtp: VTKLoader,
  pcd: PCDLoader,
  xyz: XYZLoader,
  vox: VOXLoader,
  kmz: KMZLoader,
};
</script>

<script setup vapor>
import { computed, markRaw, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import {
  Scene,
  PerspectiveCamera,
  WebGLRenderer,
  AmbientLight,
  DirectionalLight,
  Color,
  LoadingManager,
  Box3,
  Vector3,
  AnimationMixer,
  Timer,
  Mesh,
  Points,
  MeshStandardMaterial,
  PointsMaterial,
  DoubleSide,
} from 'three';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';
import { MTLLoader } from 'three/addons/loaders/MTLLoader.js';
import LoadingSpinner from "@/components/LoadingSpinner.vue";
import FloatingActionButton from "@/components/settings/FloatingActionButton.vue";
import { state, mutations, getters } from "@/store/index.ts";
import { resourcesApi } from "@/api/index.js";
import { getCachedViewToken, ensureViewToken, requestViewIdentity } from "@/api/viewToken.js";
import { getObjectProperty } from '@/utils/object.js';
import { resolveAssetFilePath, hasSiblingFile } from "@/utils/threeAssetUrl.js";
import { selectOpenFile } from "@/utils/openFile.ts";

const props = defineProps({
  fbdata: { type: Object, required: true },
  isThumbnail: { type: Boolean, default: false },
  /** When true (e.g. listing icons), add extra delay (1750ms) so total is 2s. Avoids loading when user skips past. */
  addLoadDelay: { type: Boolean, default: false },
});

const emit = defineEmits({ "load-error": () => true });

const { t } = useI18n();
const containerRef = useTemplateRef("container");

const scene = ref(null);
const camera = ref(null);
const renderer = ref(null);
const controls = ref(null);
const model = ref(null);
const loading = ref(true);
const error = ref(null);
const animationFrameId = ref(null);
const keyboardHandler = ref(null);
const initialCameraPosition = ref(null);
const initialControlsTarget = ref(null);
const backgroundColor = ref('#000000');
const resizeObserver = ref(null);
const animationMixer = ref(null);
const animations = ref([]);
const isAnimationPlaying = ref(false);
const isAutoRotating = ref(false);
const timer = ref(null);
const observer = ref(null);
const loadTimer = ref(null);
const hasInitialized = ref(false);
const isInView = ref(false);
// Source-scoped view token: one token authorizes the model and all of its
// external assets (textures, .mtl) within the same source.
const activeViewToken = ref("");
const lastRender = ref(0);

const isMobile = computed(() => getters.isMobile());
const hasAnimations = computed(() => animations.value && animations.value.length > 0);
const modelUrl = computed(() => resourceViewUrl(props.fbdata.path));
const fileExtension = computed(() => props.fbdata.name ? props.fbdata.name.split('.').pop().toLowerCase() : '');

function showControlsPrompt() {
  mutations.showPrompt({
    name: 'ThreeJSControls',
    props: {
      backgroundColor: backgroundColor.value,
      isMobile: isMobile.value,
      hasAnimations: hasAnimations.value,
      'onUpdate:backgroundColor': (newColor) => {
        backgroundColor.value = newColor;
        updateCustomBackground();
      },
    },
  });
}

async function initIntersectionObserver() {
  // Use a single global observer if possible, but for now localize config
  observer.value = new IntersectionObserver(handleIntersect, {
    root: null,
    rootMargin: "50px", // Reduced margin to avoid eager loading too many
    threshold: 0,
  });
  await nextTick();
  if (observer.value && containerRef.value instanceof Element) observer.value.observe(containerRef.value);
}

function updateSelectedState() {
  selectOpenFile(props.fbdata);
}

function handleIntersect(entries) {
  for (const entry of entries) {
    if (entry.isIntersecting) {
      isInView.value = true;
      if (!hasInitialized.value && !loadTimer.value) {
        // Always 250ms base; add 1750ms when addLoadDelay (e.g. listing icons) for 2s total
        const delay = 250 + (props.addLoadDelay ? 1750 : 0);
        loadTimer.value = setTimeout(() => {
          if (isInView.value && !hasInitialized.value) {
            hasInitialized.value = true;
            initScene();
            void loadModel();
          }
          loadTimer.value = null;
        }, delay);
      }
    } else {
      isInView.value = false;
      if (loadTimer.value) {
        clearTimeout(loadTimer.value);
        loadTimer.value = null;
      }
      if (hasInitialized.value) {
        cleanup();
        hasInitialized.value = false;
        loading.value = true;
        error.value = null;
      }
    }
  }
}

function initScene() {
  // Create scene
  scene.value = markRaw(new Scene());
  updateBackgroundColor();
  timer.value = markRaw(new Timer());

  const container = containerRef.value;
  const width = container.clientWidth;
  const height = container.clientHeight;

  camera.value = markRaw(new PerspectiveCamera(75, width / height, 0.1, 1000));
  camera.value.position.set(0, 0, 5);

  // OPTIMIZATION: Check if we can reuse a context or limit features
  // For thumbnails, we can use a simpler renderer configuration
  const rendererConfig = {
    antialias: !props.isThumbnail, // Disable antialiasing for thumbnails
    powerPreference: "high-performance",
    alpha: false, // We use a solid background
    depth: true,
    stencil: false,
  };

  renderer.value = markRaw(new WebGLRenderer(rendererConfig));
  const pixelRatioCap = props.isThumbnail ? 1 : 2;
  const pixelRatio = Math.min(window.devicePixelRatio, pixelRatioCap);
  renderer.value.setSize(Math.floor(width * pixelRatio), Math.floor(height * pixelRatio), false);
  renderer.value.domElement.style.width = "100%";
  renderer.value.domElement.style.height = "100%";
  container.appendChild(renderer.value.domElement);

  // Lights - Simplify lighting for thumbnails
  scene.value.add(markRaw(new AmbientLight(0xffffff, 0.6)));
  const dirLight1 = markRaw(new DirectionalLight(0xffffff, 0.8));
  dirLight1.position.set(1, 2, 3);
  scene.value.add(dirLight1);

  if (!props.isThumbnail) {
    // Only add secondary lights for full view
    const dirLight2 = markRaw(new DirectionalLight(0xffffff, 0.4));
    dirLight2.position.set(-1, -2, -3);
    scene.value.add(dirLight2);
  }

  // Controls
  controls.value = markRaw(new OrbitControls(camera.value, renderer.value.domElement));
  controls.value.enableDamping = true;
  controls.value.dampingFactor = 0.05;

  if (props.isThumbnail) {
    controls.value.autoRotate = true;
    controls.value.autoRotateSpeed = 2.0;
    controls.value.enableZoom = false;
    controls.value.enablePan = false;
    controls.value.enableRotate = false;
    controls.value.enabled = false;
  } else {
    controls.value.autoRotate = false;
    controls.value.autoRotateSpeed = 2.0;
  }

  animate();
}

function updateBackgroundColor() {
  if (scene.value) {
    scene.value.background = new Color(backgroundColor.value);
    updateMaterialColors();
  }
}

function updateMaterialColors() {
  if (model.value?.isMesh && model.value.material) {
    if (['stl', 'ply', 'amf'].includes(fileExtension.value)) {
      model.value.material.color.setHex(0x4fc3f7);
    }
  }
}

function updateCustomBackground() {
  if (scene.value) {
    scene.value.background = new Color(backgroundColor.value);
  }
}

function handleError(err, prefix = "Failed to load model") {
  console.error(prefix, err);
  const msg = err.message || 'Unknown error';
  if (msg.includes('JSON') || msg.includes('Unexpected token')) {
    error.value = 'Invalid file format or corrupted file.';
  } else if (msg.includes('404') || msg.includes('not found')) {
    error.value = 'File not found.';
  } else {
    error.value = `${prefix}: ${msg}`;
  }
  loading.value = false;
  if (props.isThumbnail) {
    emit('load-error', err);
  }
}

/** View URL for a model or sibling asset via viewToken (non-metered). */
function resourceViewUrl(filePath) {
  if (!filePath) {
    return "";
  }
  const viewToken = resolveViewToken();
  if (!viewToken) {
    return "";
  }
  const typeHint = filePath.split("/").pop() || filePath;
  let url;
  if (getters.isShare()) {
    url = resourcesApi.getViewURL(
      props.fbdata.source,
      filePath,
      viewToken,
      {
        path: state.shareInfo.subPath,
        hash: state.shareInfo.hash,
      },
      false,
      typeHint,
    );
  } else {
    url = resourcesApi.getViewURL(props.fbdata.source, filePath, viewToken, null, false, typeHint);
  }
  return url || "";
}

/**
 * Resolve the single source-scoped view token used for this model and all of
 * its external assets. Refreshes it if it is near expiry.
 */
async function ensureModelViewToken() {
  const viewIdentity = requestViewIdentity(state.req);
  let token = "";
  try {
    token = await ensureViewToken(props.fbdata.source);
    if (token && requestViewIdentity(state.req) === viewIdentity) {
      mutations.setRequestViewToken(token);
    }
  } catch (err) {
    console.warn("Failed to refresh view token for 3D preview:", err);
  }
  // The viewer is reused across source changes, so a refresh for a previous source must not
  // overwrite the token of the current one.
  if (requestViewIdentity(state.req) !== viewIdentity) return;
  activeViewToken.value = token || props.fbdata.viewToken || getCachedViewToken(props.fbdata.source) || "";
}

function resolveViewToken() {
  return activeViewToken.value || props.fbdata.viewToken || getCachedViewToken(props.fbdata.source) || "";
}

/** Map a loader-emitted asset URL to a view URL; passthrough for blob:, data:, external. */
function resolveTextureUrl(url) {
  const filePath = resolveAssetFilePath(url, {
    modelPath: props.fbdata.path,
    parentDirItems: props.fbdata.parentDirItems,
  });
  if (!filePath) {
    return url;
  }
  return resourceViewUrl(filePath);
}

async function loadModel() {
  await ensureModelViewToken();
  if (!modelUrl.value) {
    handleError(new Error("No view token available for model"), "Failed to load model");
    return;
  }
  loading.value = true;
  error.value = null;

  try {
    const extension = fileExtension.value;
    const LoaderClass = getObjectProperty(LOADERS, extension);
    if (!LoaderClass) throw new Error(`Unsupported 3D format: .${extension}`);

    const loadingManager = markRaw(new LoadingManager());
    loadingManager.onError = (url) => console.warn(`Error loading asset: ${url}`);
    loadingManager.setURLModifier((url) => resolveTextureUrl(url));

    const loader = new LoaderClass(loadingManager);

    // Special handlers
    if (extension === 'glb') {
      await loadGLB(loader);
    } else if (extension === 'obj') {
      loadOBJ(loader, loadingManager);
    } else {
      if (extension === 'dae') {
        const parse = loader.parse.bind(loader);
        loader.parse = (...args) => {
          const warn = console.warn;
          console.warn = (msg, ...rest) => {
            if (!String(msg).includes('Z-UP coordinate system')) warn(msg, ...rest);
          };
          try {
            return parse(...args);
          } finally {
            console.warn = warn;
          }
        };
      }
      // Standard load for all other formats including FBX
      loader.load(
        modelUrl.value,
        (data) => onModelLoaded(data, extension),
        onProgress,
        (err) => handleError(err)
      );
    }
  } catch (err) {
    handleError(err, "Error initializing loader");
  }
}

function onProgress(xhr) {
  if (xhr.lengthComputable) {
    // Progress tracking available if needed in the future
    // const percent = Math.round((xhr.loaded / xhr.total) * 100);
  }
}

async function loadGLB(loader) {
  try {
    const response = await fetch(modelUrl.value);
    if (!response.ok) throw new Error(`HTTP ${response.status}: ${response.statusText}`);
    const data = await response.arrayBuffer();

    // Verify Magic Number
    const magic = new TextDecoder().decode(new Uint8Array(data, 0, 4));
    // Strip a trailing slash first, otherwise the buffer base is the model file itself.
    const modelPath = props.fbdata.path.replace(/\/+$/, '');
    const modelDir = modelPath.slice(0, modelPath.lastIndexOf('/') + 1);

    if (magic !== 'glTF') {
      // Try text parse
      try {
         const text = new TextDecoder().decode(data);
         const json = JSON.parse(text);
         loader.parse(json, modelDir, (gltf) => onModelLoaded(gltf, 'gltf'), (err) => handleError(err, "Invalid GLB"));
      } catch (_e) {
         handleError(new Error("Invalid GLB magic number and not valid JSON"), "Corrupted File");
      }
      return;
    }

    loader.parse(
        data,
        modelDir,
        (gltf) => onModelLoaded(gltf, 'glb'),
        (err) => handleError(err, "Failed to parse GLB")
    );
  } catch (err) {
    handleError(err, "Failed to load GLB");
  }
}

function loadOBJ(loader, manager) {
  // Remove trailing slash if present before replacing extension
  const cleanPath = props.fbdata.path.replace(/\/$/, '');
  const mtlPath = cleanPath.replace(/\.obj$/i, '.mtl');
  const mtlName = mtlPath.split("/").pop();
  // Skip the .mtl request when the directory listing proves it does not exist.
  // Note: this assumes mtllib names the .mtl by basename; a differing mtllib name will still fall back gracefully.
  const mtlUrl = hasSiblingFile(props.fbdata.parentDirItems, mtlName) ? resourceViewUrl(mtlPath) : "";
  if (!mtlUrl) {
    doLoad(loader);
    return;
  }

  const mtlLoader = new MTLLoader(manager);
  mtlLoader.load(mtlUrl, (materials) => {
    materials.preload();
    loader.setMaterials(materials);
    doLoad(loader);
  }, undefined, () => {
    doLoad(loader); // Fail gracefully if MTL missing
  });
}

function doLoad(loader) {
  loader.load(
    modelUrl.value,
    (data) => onModelLoaded(data, fileExtension.value),
    onProgress,
    (err) => handleError(err)
  );
}

function onModelLoaded(loadedData, extension) {
  clearCurrentModel();

  let object;
  const ext = extension.toLowerCase();

  // Extract object based on format
  if (['gltf', 'glb', 'dae', 'usdz', 'usd', 'usda', 'usdc', 'vrml', 'wrl', 'kmz'].includes(ext)) {
    object = loadedData.scene;
  } else if (['pcd', 'xyz'].includes(ext)) {
    // Point cloud formats return Points objects directly
    object = loadedData;
  } else if (ext === 'vtk' || ext === 'vtp') {
    // VTK returns BufferGeometry, needs to be wrapped in Mesh
    const material = new MeshStandardMaterial({
      color: 0x4fc3f7,
      metalness: 0.3,
      roughness: 0.6,
    });
    object = new Mesh(loadedData, material);
  } else {
    object = loadedData; // 3mf, stl, ply, obj, amf, vox
  }

  // Format specifics
  if (ext === '3mf') object.rotation.set(-Math.PI / 2, 0, 0);

  // AMFLoader returns a Group with its own materials, so only geometry-only formats are wrapped.
  if (['stl', 'ply'].includes(ext)) {
    const material = new MeshStandardMaterial({
      color: 0x4fc3f7,
      flatShading: ext === 'stl',
      metalness: 0.3,
      roughness: 0.6,
    });
    object = new Mesh(loadedData, material);
  }

  // Point clouds need Points material
  if (['pcd', 'xyz'].includes(ext)) {
    const material = new PointsMaterial({
      size: 0.05,
      color: 0x4fc3f7,
      vertexColors: !!loadedData.geometry?.attributes?.color,
    });
    if (loadedData.material) {
      // Use existing material if provided
      object = loadedData;
    } else {
      object = new Points(loadedData.geometry || loadedData, material);
    }
  }

  // Animation Setup
  // For scene-based loaders (gltf, dae, etc.), animations are on loadedData.scene.animations
  // For direct loaders (fbx, etc.), animations are on loadedData.animations
  const animations = loadedData.scene?.animations || loadedData.animations || [];
  if (animations.length > 0) {
    setupAnimations(object, animations);
  }

  // Validation & Processing
  let hasGeometry = false;
  object.traverse((child) => {
    if (child.isMesh || child.isSkinnedMesh) {
      hasGeometry = true;
      child.castShadow = true;
      child.receiveShadow = true;
      if (child.material) {
         const mats = Array.isArray(child.material) ? child.material : [child.material];
         for (const m of mats) {
            m.side = DoubleSide;
         }
      }
    }
  });

  if (!hasGeometry) {
    handleError(new Error("Model contains no renderable geometry"));
    return;
  }

  model.value = markRaw(object);
  scene.value.add(model.value);
  centerAndScaleModel();
  loading.value = false;
}

function setupAnimations(root, localAnimations) {
    animations.value = localAnimations;
    animationMixer.value = markRaw(new AnimationMixer(root));
    for (const clip of animations.value) {
        animationMixer.value.clipAction(clip).play();
    }
    isAnimationPlaying.value = true;
}

function clearCurrentModel() {
  if (model.value && scene.value) scene.value.remove(model.value);
  if (animationMixer.value) {
    animationMixer.value.stopAllAction();
    animationMixer.value = null;
  }
  animations.value = [];
  isAnimationPlaying.value = false;
}

function centerAndScaleModel() {
  if (!model.value) return;
  model.value.updateMatrixWorld(true);
  const box = new Box3().setFromObject(model.value);

  if (box.isEmpty()) {
    model.value.position.set(0,0,0);
    return;
  }

  const center = box.getCenter(new Vector3());
  const size = box.getSize(new Vector3());
  const maxDim = Math.max(size.x, size.y, size.z);

  if (!Number.isFinite(maxDim) || maxDim === 0) return;

  model.value.position.copy(center.negate());

  const fov = camera.value.fov * (Math.PI / 180);
  const dist = Math.abs(maxDim / 2 / Math.tan(fov / 2)) * 1.5;

  camera.value.position.set(dist, dist * 0.5, dist);
  camera.value.lookAt(0, 0, 0);
  controls.value.target.set(0, 0, 0);
  controls.value.update();

  camera.value.near = Math.max(dist / 1000, 0.01);
  camera.value.far = Math.max(dist * 100, 1000);
  camera.value.updateProjectionMatrix();

  initialCameraPosition.value = camera.value.position.clone();
  initialControlsTarget.value = controls.value.target.clone();
}

function animate() {
  if (!isInView.value && props.isThumbnail) return; // Stop rendering if not in view
  animationFrameId.value = requestAnimationFrame(animate);

  // Throttle rendering for thumbnails to 30fps to save resources
  if (props.isThumbnail) {
      const now = Date.now();
      if (!lastRender.value || now - lastRender.value > 33) { // ~30fps
          lastRender.value = now;
      } else {
          return;
      }
  }

  timer.value.update();
  if (animationMixer.value && isAnimationPlaying.value) {
    animationMixer.value.update(timer.value.getDelta());
  }
  if (controls.value) controls.value.update();
  if (renderer.value && scene.value && camera.value) {
    renderer.value.render(scene.value, camera.value);
  }
}

function onWindowResize() {
  if (!containerRef.value) return;
  const { clientWidth: w, clientHeight: h } = containerRef.value;

  if (camera.value) {
    camera.value.aspect = w / h;
    camera.value.updateProjectionMatrix();
  }
  if (renderer.value) {
    const pixelRatio = Math.min(window.devicePixelRatio, props.isThumbnail ? 1 : 2);
    renderer.value.setSize(Math.floor(w * pixelRatio), Math.floor(h * pixelRatio), false);
  }
}

function cleanup() {
  if (animationFrameId.value) cancelAnimationFrame(animationFrameId.value);
  clearCurrentModel();

  if (model.value) {
    model.value.traverse((c) => {
      if (c.geometry) c.geometry.dispose();
      if (c.material) {
        for (const m of [].concat(c.material)) {
          for (const slot of TEXTURE_SLOTS) {
            m[slot]?.dispose?.();
          }
          m.dispose();
        }
      }
    });
    model.value = null;
  }

  if (renderer.value) {
    // Essential for releasing WebGL contexts
    renderer.value.dispose();
    renderer.value.domElement?.remove();
    renderer.value = null;
  }
  if (controls.value) controls.value.dispose();
  scene.value = null;
  camera.value = null;
}

function reinit() {
  activeViewToken.value = "";
  cleanup();
  initScene();
  void loadModel();
  if (!props.isThumbnail) updateSelectedState();
}

function setupKeyboardShortcuts() {
  keyboardHandler.value = (e) => {
    const k = e.key.toLowerCase();
    if (['+', '=', '-', '_', ' ', 'q', 'e', 'w', 's', 'r'].includes(k)) e.preventDefault();

    const ROT_SPEED = Math.PI / 2;
    const ZOOM = 0.3;

    if (!model.value) return;

    switch (k) {
      case ' ': if (hasAnimations.value) toggleAnimation(); else toggleAutoRotate(); break;
      case 'r': resetCamera(); break;
      case 'q': model.value.rotation.y -= ROT_SPEED; break;
      case 'e': model.value.rotation.y += ROT_SPEED; break;
      case 'w': model.value.rotation.x -= ROT_SPEED; break;
      case 's': model.value.rotation.x += ROT_SPEED; break;
      case '+': case '=': zoomCamera(-ZOOM); break;
      case '-': case '_': zoomCamera(ZOOM); break;
    }
  };
  window.addEventListener('keydown', keyboardHandler.value);
}

function toggleAnimation() {
  if (!animationMixer.value) return;
  isAnimationPlaying.value = !isAnimationPlaying.value;
  animationMixer.value.timeScale = isAnimationPlaying.value ? 1 : 0;
}

function toggleAutoRotate() {
  isAutoRotating.value = !isAutoRotating.value;
  if (controls.value) controls.value.autoRotate = isAutoRotating.value;
}

function resetCamera() {
  if (initialCameraPosition.value) {
    camera.value.position.copy(initialCameraPosition.value);
    controls.value.target.copy(initialControlsTarget.value);
    controls.value.update();
    if (model.value) {
        model.value.rotation.set(0, 0, 0);
        if (fileExtension.value === '3mf') model.value.rotation.set(-Math.PI / 2, 0, 0);
    }
  } else {
    centerAndScaleModel();
  }
}

function zoomCamera(delta) {
  const dir = new Vector3().subVectors(camera.value.position, controls.value.target).normalize();
  const dist = camera.value.position.distanceTo(controls.value.target) * (1 + delta);
  if (dist > camera.value.near * 2 && dist < camera.value.far / 2) {
    camera.value.position.copy(controls.value.target.clone().add(dir.multiplyScalar(dist)));
    controls.value.update();
  }
}

watch(() => props.fbdata?.path, () => { reinit(); });

onMounted(() => {
  backgroundColor.value = '#000000';

  if (props.isThumbnail) {
    initIntersectionObserver();
  } else {
    // Full viewer: always 250ms base; add 1750ms when addLoadDelay (total 2s) to avoid loading when skipping
    const delay = 250 + (props.addLoadDelay ? 1750 : 0);
    loading.value = true;
    loadTimer.value = setTimeout(() => {
      initScene();
      loadModel();
      setupKeyboardShortcuts();
      updateSelectedState();
      loadTimer.value = null;
    }, delay);
  }

  window.addEventListener('resize', onWindowResize);
  if (containerRef.value) {
    resizeObserver.value = new ResizeObserver(() => onWindowResize());
    resizeObserver.value.observe(containerRef.value);
  }
});

onBeforeUnmount(() => {
  cleanup();
  window.removeEventListener('resize', onWindowResize);
  if (keyboardHandler.value) window.removeEventListener('keydown', keyboardHandler.value);
  if (resizeObserver.value) resizeObserver.value.disconnect();
  if (observer.value) {
    observer.value.disconnect();
    observer.value = null;
  }
  if (loadTimer.value) clearTimeout(loadTimer.value);
});
</script>

<style scoped>
.threejs-viewer {
  width: 100%;
  height: 100%;
  position: relative;
  overflow: hidden;
}

.threejs-viewer canvas {
  display: block;
  width: 100% !important;
  height: 100% !important;
  position: absolute;
  top: 0;
  left: 0;
}

.loading-overlay, .error-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--background);
  z-index: 10;
}

.error-content {
  text-align: center;
  padding: var(--space-8);
  max-width: 500px;
}

.error-content i {
  font-size: var(--symbol-2xl);
  color: var(--dangerText);
  margin-bottom: var(--space-4);
}

.error-content h3 {
  color: var(--textPrimary);
  margin-bottom: var(--space-2);
}

.error-content p {
  color: var(--textSecondary);
}
</style>
