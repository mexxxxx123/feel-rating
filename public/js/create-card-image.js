(function () {
  const imageInput = document.querySelector("#card-image");
  const dropzone = document.querySelector("#card-image-dropzone");
  const preview = document.querySelector("#card-image-preview");
  const result = document.querySelector("#create-card-result");
  const form = document.querySelector(".CreateCardForm");

  if (!imageInput || !dropzone || !preview || !result || !form) {
    return;
  }

  const maxImageSize = 10 * 1024 * 1024;
  const allowedImageTypes = new Set([
    "image/jpeg",
    "image/png",
    "image/webp",
  ]);
  const allowedImageExtensions = /\.(jpe?g|png|webp)$/i;

  let previewURL = "";
  let dragDepth = 0;

  function showError(message) {
    const notification = document.createElement("div");
    notification.className = "notification notification__fail";
    notification.textContent = message;
    result.replaceChildren(notification);
  }

  function clearError() {
    result.replaceChildren();
  }

  function clearPreview() {
    if (previewURL) {
      URL.revokeObjectURL(previewURL);
      previewURL = "";
    }

    preview.removeAttribute("src");
    preview.hidden = true;
    dropzone.classList.remove("CardImageDropzone--has-image");
  }

  function setImage(file) {
    if (!file) {
      showError(
        "Браузер не передал файл. Попробуйте перетащить его из обычного файлового менеджера или выбрать нажатием.",
      );
      return;
    }

    const hasAllowedType = allowedImageTypes.has(file.type);
    const hasAllowedExtension = allowedImageExtensions.test(file.name);

    if (!hasAllowedType && !hasAllowedExtension) {
      imageInput.value = "";
      clearPreview();
      showError("Поддерживаются только изображения JPEG, PNG и WebP");
      return;
    }

    if (file.size > maxImageSize) {
      imageInput.value = "";
      clearPreview();
      showError("Изображение слишком большое. Максимальный размер - 10 МБ");
      return;
    }

    const transfer = new DataTransfer();
    transfer.items.add(file);
    imageInput.files = transfer.files;

    clearPreview();
    clearError();

    previewURL = URL.createObjectURL(file);
    preview.src = previewURL;
    preview.hidden = false;
    dropzone.classList.add("CardImageDropzone--has-image");
  }

  imageInput.addEventListener("change", function () {
    setImage(imageInput.files[0]);
  });

  dropzone.addEventListener("click", function (event) {
    if (event.target !== imageInput) {
      imageInput.click();
    }
  });

  dropzone.addEventListener("keydown", function (event) {
    if (event.key !== "Enter" && event.key !== " ") {
      return;
    }

    event.preventDefault();
    imageInput.click();
  });

  dropzone.addEventListener("dragenter", function (event) {
    event.preventDefault();
    event.stopPropagation();
    dragDepth += 1;
    dropzone.classList.add("CardImageDropzone--dragover");
  });

  dropzone.addEventListener("dragover", function (event) {
    event.preventDefault();
    event.stopPropagation();
    event.dataTransfer.dropEffect = "copy";
    dropzone.classList.add("CardImageDropzone--dragover");
  });

  dropzone.addEventListener("dragleave", function (event) {
    event.preventDefault();
    event.stopPropagation();
    dragDepth = Math.max(0, dragDepth - 1);
    if (dragDepth === 0) {
      dropzone.classList.remove("CardImageDropzone--dragover");
    }
  });

  dropzone.addEventListener("drop", function (event) {
    event.preventDefault();
    event.stopPropagation();
    dragDepth = 0;
    dropzone.classList.remove("CardImageDropzone--dragover");

    const fileItem = Array.from(event.dataTransfer.items ?? []).find(
      function (item) {
        return item.kind === "file";
      },
    );
    const droppedFile =
      fileItem?.getAsFile() ?? event.dataTransfer.files.item(0);

    setImage(droppedFile);
  });

  document.addEventListener("paste", function (event) {
    const imageItem = Array.from(event.clipboardData?.items ?? []).find(
      function (item) {
        return item.kind === "file" && item.type.startsWith("image/");
      },
    );

    if (!imageItem) {
      return;
    }

    event.preventDefault();
    setImage(imageItem.getAsFile());
  });

  document.body.addEventListener("htmx:afterRequest", function (event) {
    if (event.detail.elt !== form || !event.detail.successful) {
      return;
    }

    clearPreview();
    clearError();
  });

  window.addEventListener("beforeunload", function () {
    if (previewURL) {
      URL.revokeObjectURL(previewURL);
    }
  });
})();
