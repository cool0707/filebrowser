<template>
  <transition-group name="toast" tag="div" class="toast-container">
    <div
      v-for="toast in toasts"
      :key="toast.id"
      :class="['toast', `toast--${toast.type}`]"
    >
      <i v-if="toast.icon" :class="getIconClass(toast.icon)">{{ toast.icon }}</i>
      <span class="toast-message">{{ toast.message }}</span>
    </div>
  </transition-group>
</template>

<script>
import { getIconClass } from "@/utils/material-symbols.js";

export default {
  name: "Toast",
  props: {
    toasts: {
      type: Array,
      default: () => [],
    },
  },
  methods: {
    getIconClass,
  },
};
</script>

<style scoped>
.toast-container {
  position: fixed;
  bottom: 2em;
  left: 50%;
  transform: translateX(-50%);
  z-index: 10000;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  pointer-events: none;
}

.toast {
  padding: var(--space-4);
  display: flex;
  align-items: center;
  gap: var(--space-2);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-md);
  font-weight: var(--weight-normal);
  color: var(--onColor);
  min-width: 250px;
  max-width: 500px;
}

/* Toast Types - using existing color variables */
.toast--success {
  background: var(--success);
}

.toast--error {
  background: var(--danger);
}

.toast--info {
  background: var(--primaryColor);
}

.toast--warning {
  background: var(--warning);
}

.toast i {
  font-size: var(--symbol-md);
  flex-shrink: 0;
}

.toast-message {
  flex: 1;
}

/* Animations */
.toast-enter-active {
  animation: toast-in 0.3s ease-out;
}

.toast-leave-active {
  animation: toast-out 0.3s ease-in;
}

@keyframes toast-in {
  from {
    opacity: 0;
    transform: translateY(1em);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes toast-out {
  from {
    opacity: 1;
    transform: translateY(0);
  }
  to {
    opacity: 0;
    transform: translateY(1em);
  }
}

/* Responsive */
@media (width <= 768px) {
  .toast-container {
    bottom: 1em;
    left: 1em;
    right: 1em;
    transform: none;
  }
  .toast {
    width: 100%;
    max-width: none;
  }
}
</style>
