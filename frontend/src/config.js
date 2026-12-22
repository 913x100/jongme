const appUrl = process.env.VUE_APP_URL || window.location.origin;

const config = {
  appUrl,
  apiUrl: process.env.VUE_APP_API_URL || "/api",
  fb: {
    appId: process.env.VUE_APP_FB_APP_ID || "",
    redirectUri: `${appUrl}/auth&scope=manage_pages,pages_show_list,pages_messaging,email,publish_pages&response_type=code`
  }
};

export { config };
