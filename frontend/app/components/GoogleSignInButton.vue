<script setup lang="ts">
// «Continuar con Google» following Google's sign-in branding guidelines
// (https://developers.google.com/identity/branding-guidelines): the unmodified "G" logo,
// Roboto Medium 14/20, 40 px tall, and Google's light and dark colors. Full width: the
// logo stays on the left and the text is centered.
defineProps<{ loading?: boolean, disabled?: boolean }>()
defineEmits<{ click: [event: MouseEvent] }>()
</script>

<template>
  <button
    type="button"
    class="gsi-button"
    :disabled="disabled"
    :aria-busy="loading || undefined"
    @click="$emit('click', $event)"
  >
    <span class="gsi-icon" aria-hidden="true">
      <UIcon v-if="loading" name="i-lucide-loader-circle" class="size-[18px] animate-spin" />
      <svg v-else viewBox="0 0 48 48" class="size-[18px]">
        <path fill="#EA4335" d="M24 9.5c3.54 0 6.71 1.22 9.21 3.6l6.85-6.85C35.9 2.38 30.47 0 24 0 14.62 0 6.51 5.38 2.56 13.22l7.98 6.19C12.43 13.72 17.74 9.5 24 9.5z" />
        <path fill="#4285F4" d="M46.98 24.55c0-1.57-.15-3.09-.38-4.55H24v9.02h12.94c-.58 2.96-2.26 5.48-4.78 7.18l7.73 6c4.51-4.18 7.09-10.36 7.09-17.65z" />
        <path fill="#FBBC05" d="M10.53 28.59c-.48-1.45-.76-2.99-.76-4.59s.27-3.14.76-4.59l-7.98-6.19C.92 16.46 0 20.12 0 24c0 3.88.92 7.54 2.56 10.78l7.97-6.19z" />
        <path fill="#34A853" d="M24 48c6.48 0 11.93-2.13 15.89-5.81l-7.73-6c-2.15 1.45-4.92 2.3-8.16 2.3-6.26 0-11.57-4.22-13.47-9.91l-7.98 6.19C6.51 42.62 14.62 48 24 48z" />
      </svg>
    </span>
    <span class="gsi-label">Continuar con Google</span>
  </button>
</template>

<style scoped>
.gsi-button {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 40px;
  padding: 0 12px;
  border: 1px solid #747775;
  border-radius: 4px;
  background: #fff;
  color: #1f1f1f;
  font-family: 'Roboto', arial, sans-serif;
  font-size: 14px;
  font-weight: 500;
  line-height: 20px;
  letter-spacing: 0.25px;
  cursor: pointer;
  overflow: hidden;
  transition: background-color 0.218s, border-color 0.218s, box-shadow 0.218s;
}

/* Google's state layer: a tint over the fill on hover and focus. */
.gsi-button::before {
  content: '';
  position: absolute;
  inset: 0;
  background: #303030;
  opacity: 0;
  transition: opacity 0.218s;
}

.gsi-button:not(:disabled):hover {
  box-shadow: 0 1px 2px 0 rgb(60 64 67 / 0.3), 0 1px 3px 1px rgb(60 64 67 / 0.15);
}

.gsi-button:not(:disabled):hover::before {
  opacity: 0.08;
}

.gsi-button:not(:disabled):focus-visible {
  outline: 2px solid var(--ui-primary);
  outline-offset: 2px;
}

.gsi-button:not(:disabled):focus-visible::before,
.gsi-button:not(:disabled):active::before {
  opacity: 0.12;
}

.gsi-button:disabled {
  cursor: default;
  border-color: #1f1f1f1f;
  background: #ffffff61;
}

.gsi-button:disabled .gsi-icon,
.gsi-button:disabled .gsi-label {
  opacity: 0.38;
}

/* Full width: the logo keeps its place on the left, the text stays centered. */
.gsi-icon {
  position: absolute;
  left: 12px;
  display: flex;
}

.gsi-label {
  position: relative;
  padding: 0 28px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.dark .gsi-button {
  border-color: #8e918f;
  background: #131314;
  color: #e3e3e3;
}

.dark .gsi-button::before {
  background: #fff;
}

.dark .gsi-button:disabled {
  border-color: #8e918f1f;
  background: #13131461;
}
</style>
