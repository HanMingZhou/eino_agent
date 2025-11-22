<template>
  <div class="home">
    <!-- Hero Section -->
    <div class="hero">
      <div class="hero__logo">
        <div class="logo__avatar">
          <span class="avatar-icon">✨</span>
        </div>
        <h1 class="logo__title">Andreia</h1>
        <p class="logo__signature">A n d r e i a</p>
        <p class="logo__subtitle">AI 驱动的智能平台</p>
      </div>
    </div>

    <!-- CTA Section -->
    <section class="cta-section">
      <div class="section-header">
        <h2 class="section-title">准备好开始了吗？ 🎉</h2>
        <p class="section-subtitle">无论你需要什么帮助，Andreia 都在这里等你</p>
      </div>
      
      <div class="cta-carousel">
        <div class="cta-cards">
          <RouterLink to="/agent" class="app-card card">
            <div class="app-card__header">
              <div class="app-card__icon">✨</div>
              <div class="app-card__badge">开始使用</div>
            </div>
            <h3 class="app-card__title">AI 超级智能体</h3>
            <p class="app-card__desc">
              工作学习压力大？任务太多理不清？<br/>
              我能帮你规划、分解、执行，让效率翻倍 🚀
            </p>
            <div class="app-card__cta">
              <span>立即体验</span>
              <span class="cta-arrow">→</span>
            </div>
          </RouterLink>

          <RouterLink to="/financial" class="app-card card">
            <div class="app-card__header">
              <div class="app-card__icon">📊</div>
              <div class="app-card__badge">金融分析</div>
            </div>
            <h3 class="app-card__title">AI 金融分析师</h3>
            <p class="app-card__desc">
              想了解股市走势？不知道如何投资？<br/>
              实时分析美股A股，提供专业投资建议 💹
            </p>
            <div class="app-card__cta">
              <span>开始分析</span>
              <span class="cta-arrow">→</span>
            </div>
          </RouterLink>

          <RouterLink to="/love" class="app-card card">
            <div class="app-card__header">
              <div class="app-card__icon">💕</div>
              <div class="app-card__badge">恋爱咨询</div>
            </div>
            <h3 class="app-card__title">AI 恋爱大师</h3>
            <p class="app-card__desc">
              恋爱中遇到困惑？不知道怎么表达？<br/>
              让我来帮你分析 TA 的心思，教你最甜蜜的话术 💌
            </p>
            <div class="app-card__cta">
              <span>开始咨询</span>
              <span class="cta-arrow">→</span>
            </div>
          </RouterLink>
        </div>
      </div>
    </section>

    <!-- Features Section -->
    <section class="features-section">
    <div class="section-header">
      <h2 class="section-title">✨ 为什么选择 Andreia</h2>
      <p class="section-subtitle">强大功能，极致体验</p>
    </div>
    
    <div class="features">
      <div class="feature card">
        <div class="feature__icon-wrapper">
          <div class="feature__icon">💝</div>
        </div>
        <h3 class="feature__title">懂你的 AI</h3>
        <p class="feature__desc">不只是回答问题，更能理解你的情绪和需求，给出最贴心的建议</p>
      </div>
      
      <div class="feature card">
        <div class="feature__icon-wrapper">
          <div class="feature__icon">⚡</div>
        </div>
        <h3 class="feature__title">闪电响应</h3>
        <p class="feature__desc">毫秒级响应速度，流畅的打字效果，就像真人在和你聊天</p>
      </div>
      
      <div class="feature card">
        <div class="feature__icon-wrapper">
          <div class="feature__icon">🎨</div>
        </div>
        <h3 class="feature__title">颜值在线</h3>
        <p class="feature__desc">精心设计的界面，每一个细节都充满温度和美感</p>
      </div>
    </div>
    </section>
  </div>
</template>

<script setup>
import { RouterLink } from 'vue-router'
</script>

<style scoped>
.home { 
  display: flex; 
  flex-direction: column;
  gap: 0; 
  padding: 0;
  margin: -16px -16px 0 -16px;
  width: 100vw;
  position: relative;
  left: 50%;
  right: 50%;
  margin-left: -50vw;
  margin-right: -50vw;
  min-height: 100vh;
}

/* Hero Section */
.hero { 
  position: relative; 
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
  background: linear-gradient(180deg, #667eea 0%, #764ba2 70%, #f093fb 100%);
}

.hero__logo {
  text-align: center;
  animation: fadeInUp 0.8s ease-out;
}

@keyframes fadeInUp {
  from {
    opacity: 0;
    transform: translateY(30px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.logo__avatar {
  width: 140px;
  height: 140px;
  margin: 0 auto 32px;
  background: rgba(255, 255, 255, 0.2);
  backdrop-filter: blur(10px);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.2);
  transition: all 0.3s ease;
  position: relative;
  border: 2px solid rgba(255, 255, 255, 0.3);
}

.logo__avatar::before {
  content: '';
  position: absolute;
  inset: -4px;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.3), rgba(255, 255, 255, 0.1));
  border-radius: 50%;
  opacity: 0.5;
  filter: blur(12px);
  z-index: -1;
}

.avatar-icon {
  font-size: 72px;
  filter: drop-shadow(0 2px 8px rgba(255, 255, 255, 0.3));
}

.logo__avatar:hover {
  transform: scale(1.08) rotate(5deg);
  box-shadow: 0 16px 48px rgba(0, 0, 0, 0.3);
}

.logo__title {
  margin: 0 0 8px 0;
  font-size: 56px;
  font-weight: 800;
  color: white;
  letter-spacing: -1px;
  text-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
}

.logo__signature {
  margin: 0 0 16px 0;
  font-size: 28px;
  font-family: 'Brush Script MT', 'Lucida Handwriting', cursive;
  font-style: italic;
  color: rgba(255, 255, 255, 0.95);
  font-weight: 400;
  letter-spacing: 2px;
  text-shadow: 0 2px 10px rgba(0, 0, 0, 0.2);
  animation: fadeInSignature 1s ease-out 0.3s both;
}

@keyframes fadeInSignature {
  from {
    opacity: 0;
    transform: translateX(-20px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}

.logo__subtitle {
  margin: 0;
  font-size: 20px;
  color: rgba(255, 255, 255, 0.9);
  font-weight: 500;
}

/* Section Headers */
.section-header {
  text-align: center;
  margin-bottom: 48px;
  position: relative;
  z-index: 1;
}

.section-title {
  margin: 0 0 12px 0;
  font-size: 42px;
  font-weight: 800;
  color: white;
  text-shadow: 0 4px 20px rgba(0, 0, 0, 0.2);
}

.section-subtitle {
  margin: 0;
  font-size: 20px;
  color: rgba(255, 255, 255, 0.95);
  font-weight: 500;
}

/* Features Section */
.features-section {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 80px 40px;
  background: linear-gradient(180deg, #a8edea 0%, #b8f5ea 30%, #fed6e3 100%);
  position: relative;
}

.features-section::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: radial-gradient(circle at 50% 50%, rgba(255, 255, 255, 0.1) 0%, transparent 50%);
  pointer-events: none;
}

.features { 
  display: flex;
  justify-content: center;
  align-items: stretch;
  gap: 100px;
  margin: 0 auto;
  width: 100%;
  position: relative;
  z-index: 1;
  padding: 0 40px;
  flex-wrap: wrap;
}

.feature { 
  width: 450px;
  min-height: 280px;
  padding: 32px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 20px;
  text-align: center;
  transition: all 0.3s ease;
  background: rgba(255, 255, 255, 0.8);
  backdrop-filter: blur(10px);
  border: 1px solid rgba(255, 255, 255, 0.3);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
}

.feature:hover { 
  transform: translateY(-8px);
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(255, 255, 255, 0.4);
  box-shadow: 0 16px 48px rgba(0, 0, 0, 0.15);
}

.feature__icon-wrapper {
  width: 64px;
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, rgba(255, 107, 157, 0.1), rgba(167, 139, 250, 0.1));
  border-radius: 50%;
  transition: all 0.3s ease;
}

.feature:hover .feature__icon-wrapper {
  transform: scale(1.1);
}

.feature__icon { 
  font-size: 32px; 
}

.feature__title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  color: var(--text);
}

.feature__desc {
  margin: 0;
  font-size: 14px;
  line-height: 1.6;
  color: var(--muted);
}

/* Apps Section */
.apps-section {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 80px 0;
  background: linear-gradient(180deg, #4facfe 0%, #00f2fe 70%, #a8edea 100%);
  position: relative;
}

.apps-section::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: radial-gradient(circle at 80% 20%, rgba(255, 255, 255, 0.1) 0%, transparent 50%),
              radial-gradient(circle at 20% 80%, rgba(255, 255, 255, 0.1) 0%, transparent 50%);
  pointer-events: none;
}


.app-card { 
  width: 450px;
  min-height: 320px;
  padding: 32px; 
  display: flex;
  flex-direction: column;
  gap: 20px;
  text-decoration: none; 
  color: inherit; 
  transition: all 0.3s ease;
  position: relative;
  overflow: hidden;
  flex-shrink: 0;
  background: rgba(254, 254, 254, 0.65);
  backdrop-filter: blur(10px);
  border: 1px solid rgba(255, 255, 255, 0.3);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
}

.app-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(90deg, #ff6b9d, #a78bfa);
  transform: scaleX(0);
  transition: transform 0.3s ease;
}

.app-card:hover::before {
  transform: scaleX(1);
}

.app-card:hover { 
  transform: translateY(-8px);
  background: rgba(255, 255, 255, 0.95);
  border: 1px solid rgba(255, 255, 255, 0.5);
  box-shadow: 0 16px 48px rgba(0, 0, 0, 0.15);
}

.app-card__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.app-card__icon { 
  width: 64px; 
  height: 64px; 
  border-radius: 20px; 
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, rgba(255, 107, 157, 0.1), rgba(167, 139, 250, 0.1));
  font-size: 32px; 
  transition: all 0.3s ease;
}

.app-card:hover .app-card__icon {
  transform: scale(1.1) rotate(5deg);
}

.app-card__badge {
  padding: 6px 14px;
  background: linear-gradient(135deg, #ff6b9d, #ff8fab);
  color: white;
  font-size: 12px;
  font-weight: 600;
  border-radius: 15px;
}

.app-card__title { 
  margin: 0; 
  font-size: 24px; 
  font-weight: 700;
  color: var(--text);
}

.app-card__desc { 
  margin: 0; 
  color: var(--muted); 
  font-size: 15px; 
  line-height: 1.6;
}

.app-card__features {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.feature-tag {
  padding: 6px 12px;
  background: var(--ai-bubble);
  border: 1px solid var(--border);
  border-radius: 15px;
  font-size: 12px;
  color: var(--text);
}

.app-card__cta { 
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--primary); 
  font-weight: 600; 
  font-size: 16px;
}

.cta-arrow {
  transition: transform 0.3s ease;
}

.app-card:hover .cta-arrow {
  transform: translateX(4px);
}

/* CTA Section */
.cta-section {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 80px 0;
  background: linear-gradient(180deg, #f093fb 0%, #f5576c 60%, #4facfe 90%, #a8edea 100%);
  position: relative;
}

.cta-section::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: radial-gradient(circle at 20% 50%, rgba(255, 255, 255, 0.1) 0%, transparent 50%),
              radial-gradient(circle at 80% 80%, rgba(255, 255, 255, 0.1) 0%, transparent 50%);
  pointer-events: none;
}

.cta-carousel {
  width: 100%;
  overflow: hidden;
  position: relative;
  z-index: 1;
}

.cta-cards {
  display: flex;
  gap: 100px;
  justify-content: center;
  padding: 0 40px;
  flex-wrap: wrap;
}

/* Featured App Card (Financial Analysis) */
.app-card--featured .app-card__badge {
  background: linear-gradient(135deg, #667eea, #764ba2);
}

.app-card--featured .app-card__icon {
  background: linear-gradient(135deg, rgba(102, 126, 234, 0.15), rgba(118, 75, 162, 0.15));
}

.app-card--featured::before {
  background: linear-gradient(90deg, #667eea, #764ba2);
}

/* Responsive */
@media (max-width: 768px) {
  .logo__avatar {
    width: 100px;
    height: 100px;
    font-size: 52px;
  }
  
  .avatar-icon {
    font-size: 56px;
  }
  
  .logo__title {
    font-size: 42px;
  }
  
  .logo__subtitle {
    font-size: 16px;
  }
  
  .section-title {
    font-size: 28px;
  }
  
  .cta-cards,
  .features {
    flex-direction: column;
    padding: 0 20px;
  }
  
  .app-card,
  .feature {
    min-width: 100%;
    max-width: 100%;
  }
  
  .logo__signature {
    font-size: 22px;
  }
}
</style>

