<!--
  Demo-mode stand-in for Facebook Messenger. Every tap is sent to the real
  webhook (/api/fb/webhook) as the event Messenger would send; the bot's replies
  are read back from the demo outbox (/api/demo/messages). Web-URL buttons open
  the booking page in an in-app sheet, like Messenger's webview.
-->
<template>
  <div class="sim">
    <div class="sim_header">
      <div class="sim_avatar">JM</div>
      <div>
        <div class="sim_title">{{ pageName }}</div>
        <div class="sim_subtitle">Messenger · simulated</div>
      </div>
    </div>

    <div class="sim_thread" ref="thread">
      <div v-if="!items.length" class="sim_empty">
        กด “จองบริการ” เพื่อเริ่มคุยกับบอท<br />
        <small>Tap “Book a service” to start</small>
      </div>
      <div v-for="(item, i) in items" :key="i" :class="['sim_row', item.from]">
        <div class="sim_bubble">
          <div>{{ item.text }}</div>
          <a
            v-for="(btn, j) in item.buttons"
            :key="'b' + j"
            class="sim_button"
            href="#"
            @click.prevent="openWebview(btn.url)"
          >{{ btn.title }}</a>
        </div>
        <div v-if="item.quickReplies.length && i === items.length - 1" class="sim_quick">
          <button
            v-for="(qr, j) in item.quickReplies"
            :key="'q' + j"
            class="sim_chip"
            @click="sendQuickReply(qr)"
          >{{ qr.title }}</button>
        </div>
      </div>
    </div>

    <div class="sim_menu">
      <button class="sim_menu_item" @click="sendPostback('จองบริการ', 1)">จองบริการ · Book</button>
      <button class="sim_menu_item" @click="sendPostback('ยกเลิกการจอง', -1)">ยกเลิกการจอง · Cancel</button>
    </div>

    <a-drawer
      placement="bottom"
      title="Jongme"
      height="92%"
      :visible="!!webviewUrl"
      :bodyStyle="{ padding: 0, height: '100%' }"
      @close="webviewUrl = null"
    >
      <iframe v-if="webviewUrl" :src="webviewUrl" class="sim_webview" title="Booking"></iframe>
    </a-drawer>
  </div>
</template>

<script>
import axios from "axios";
import { config } from "@/config";

const PSID = "demo-customer";

export default {
  data() {
    return {
      pageId: config.demo.pageId,
      pageName: config.demo.pageName,
      items: [],
      lastSeq: 0,
      webviewUrl: null,
      timer: null
    };
  },
  mounted() {
    this.poll();
    this.timer = setInterval(this.poll, 800);
  },
  beforeDestroy() {
    clearInterval(this.timer);
  },
  methods: {
    async poll() {
      const res = await axios.get(`${config.apiUrl}/demo/messages`, {
        params: { psid: PSID, after: this.lastSeq }
      });
      if (!res.data.length) return;
      res.data.forEach(m => {
        this.lastSeq = m.seq;
        this.items.push(this.toItem(m.message));
      });
      this.webviewUrl = null; // a new bot reply means the webview flow finished
      this.scrollDown();
    },
    toItem(message) {
      const item = { from: "bot", text: message.text || "", buttons: [], quickReplies: [] };
      (message.quick_replies || []).forEach(qr =>
        item.quickReplies.push({ title: qr.title, payload: qr.payload })
      );
      const payload = message.attachment && message.attachment.payload;
      if (payload) {
        item.text = payload.text || "";
        (payload.buttons || [])
          .filter(b => b.type === "web_url")
          .forEach(b => item.buttons.push({ title: b.title, url: b.url }));
      }
      return item;
    },
    sendPostback(title, stepId) {
      const payload = JSON.stringify({ step_id: stepId, page_id: this.pageId });
      this.say(title);
      return this.webhook({ postback: { title, payload } });
    },
    sendQuickReply(qr) {
      this.say(qr.title);
      return this.webhook({
        message: { mid: `demo-${Date.now()}`, text: qr.title, quick_reply: { payload: qr.payload } }
      });
    },
    webhook(event) {
      return axios.post(`${config.apiUrl}/fb/webhook`, {
        object: "page",
        entry: [
          {
            id: this.pageId,
            time: Date.now(),
            messaging: [
              {
                sender: { id: PSID },
                recipient: { id: this.pageId },
                timestamp: Date.now(),
                ...event
              }
            ]
          }
        ]
      });
    },
    say(text) {
      this.items.push({ from: "user", text, buttons: [], quickReplies: [] });
      this.scrollDown();
    },
    openWebview(url) {
      // The bot links to WEB_URL; load the same path from this origin.
      const u = new URL(url, window.location.origin);
      this.webviewUrl = u.pathname + u.search;
    },
    scrollDown() {
      this.$nextTick(() => {
        const el = this.$refs.thread;
        if (el) el.scrollTop = el.scrollHeight;
      });
    }
  }
};
</script>

<style scoped>
.sim {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: #fff;
}
.sim_header {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border-bottom: 1px solid #eee;
}
.sim_avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: #f5a623;
  color: #fff;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
}
.sim_title {
  font-weight: 600;
}
.sim_subtitle {
  font-size: 12px;
  color: #999;
}
.sim_thread {
  flex: 1;
  overflow-y: auto;
  padding: 12px;
}
.sim_empty {
  text-align: center;
  color: #999;
  margin-top: 40%;
}
.sim_row {
  display: flex;
  flex-direction: column;
  margin-bottom: 8px;
}
.sim_row.user {
  align-items: flex-end;
}
.sim_row.bot {
  align-items: flex-start;
}
.sim_bubble {
  max-width: 78%;
  padding: 8px 12px;
  border-radius: 18px;
  white-space: pre-line;
  background: #f0f0f0;
}
.user .sim_bubble {
  background: #0084ff;
  color: #fff;
}
.sim_button {
  display: block;
  margin-top: 8px;
  padding: 6px 0;
  border-top: 1px solid #ddd;
  text-align: center;
  font-weight: 600;
  color: #0084ff;
}
.sim_quick {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 6px;
}
.sim_chip {
  border: 1px solid #0084ff;
  color: #0084ff;
  background: #fff;
  border-radius: 16px;
  padding: 4px 12px;
  cursor: pointer;
}
.sim_menu {
  display: flex;
  border-top: 1px solid #eee;
}
.sim_menu_item {
  flex: 1;
  padding: 12px;
  border: none;
  background: #fafafa;
  cursor: pointer;
  font-weight: 500;
}
.sim_menu_item + .sim_menu_item {
  border-left: 1px solid #eee;
}
.sim_webview {
  width: 100%;
  height: calc(92vh - 56px); /* drawer height minus its title bar */
  border: 0;
}
</style>
