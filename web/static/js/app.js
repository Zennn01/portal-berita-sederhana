document.addEventListener("DOMContentLoaded", () => {
  const slider = document.querySelector(".hero-slider");
  if (slider) initHeroSlider(slider);
});

function initHeroSlider(slider) {
  const slides = Array.from(slider.querySelectorAll(".hero-slide"));
  const dotsWrap = document.querySelector(".hero-dots");
  if (slides.length === 0) return;

  let active = 0;
  let timer = null;
  const title = document.querySelector("#hero-title");
  const excerpt = document.querySelector("#hero-excerpt");
  const link = document.querySelector("#hero-link");

  const show = (index) => {
    active = index;
    slides.forEach((slide, i) => {
      const isActive = i === active;
      slide.classList.toggle("is-active", isActive);
      slide.style.opacity = isActive ? "1" : "0";
      slide.style.zIndex = isActive ? "2" : "0";
      slide.style.transform = isActive ? "scale(1.08)" : "scale(1.02)";
    });
    if (dotsWrap) {
      Array.from(dotsWrap.children).forEach((dot, i) => dot.classList.toggle("is-active", i === active));
    }
    const slide = slides[active];
    if (slide) {
      if (title && slide.dataset.title) title.textContent = slide.dataset.title;
      if (excerpt && slide.dataset.excerpt) excerpt.textContent = slide.dataset.excerpt;
      if (link && slide.dataset.url) link.href = slide.dataset.url;
    }
  };

  const restart = () => {
    if (timer) clearInterval(timer);
    if (slides.length > 1) timer = setInterval(() => show((active + 1) % slides.length), 3000);
  };

  if (dotsWrap) {
    dotsWrap.innerHTML = "";
    slides.forEach((slide, i) => {
      const button = document.createElement("button");
      button.type = "button";
      button.title = slide.dataset.title || `Slide ${i + 1}`;
      button.addEventListener("click", () => { show(i); restart(); });
      dotsWrap.appendChild(button);
    });
  }

  show(0);
  restart();
}
