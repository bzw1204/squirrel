package com.github.catvod.spider;

import android.content.Context;
import android.text.TextUtils;
import com.github.catvod.crawler.Spider;
import com.github.catvod.crawler.SpiderDebug;
import com.github.catvod.spider.merge.p001A.C0043a;
import com.github.catvod.spider.merge.p145a.C2476a;
import com.github.catvod.spider.merge.p146b.C2491h;
import com.github.catvod.spider.merge.p147c.C2510a;
import com.github.catvod.spider.merge.p147c.C2512c;
import com.github.catvod.spider.merge.p147c.C2514e;
import com.github.catvod.spider.merge.p155k.C2557b;
import com.google.gson.JsonObject;
import java.net.URLEncoder;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/* loaded from: classes.dex */
public class AppSy extends Spider {

    /* renamed from: a */
    private String f52a;

    /* renamed from: b */
    private String f53b;

    /* renamed from: c */
    private String f54c;

    /* renamed from: d */
    private String f55d;

    /* renamed from: e */
    private Map<String, String> f56e;

    /* renamed from: f */
    private String f57f;

    /* renamed from: g */
    private String f58g = "";

    /* renamed from: h */
    private String f59h = "";

    /* JADX WARN: Type inference failed for: r4v6, types: [java.util.HashMap, java.util.Map<java.lang.String, java.lang.String>] */
    /* renamed from: a */
    private void m29a() {
        try {
            JSONObject jSONObject = new JSONObject(C2476a.m5814a(C2557b.m6224l(this.f52a + "/shark/api.php?action=configs", m33e()), this.f54c));
            JSONObject jSONObjectOptJSONObject = jSONObject.optJSONObject("config");
            this.f58g = jSONObjectOptJSONObject.optString("versionName");
            this.f57f = jSONObjectOptJSONObject.optString("hulue").split("&")[0];
            this.f59h = jSONObjectOptJSONObject.optString("ua");
            JSONArray jSONArrayOptJSONArray = jSONObject.optJSONArray("playerinfos");
            for (int i = 0; i < jSONArrayOptJSONArray.length(); i++) {
                JSONObject jSONObjectOptJSONObject2 = jSONArrayOptJSONArray.optJSONObject(i);
                String strOptString = jSONObjectOptJSONObject2.optString("playerjiekou");
                if (!TextUtils.isEmpty(strOptString)) {
                    String strOptString2 = jSONObjectOptJSONObject2.optString("playername");
                    String strM5814a = C2476a.m5814a(strOptString, this.f57f);
                    if (!TextUtils.isEmpty(strM5814a)) {
                        this.f56e.put(strOptString2, strM5814a);
                    }
                }
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    /* renamed from: b */
    private String m30b(String str) {
        if (!str.startsWith("http")) {
            str = C2491h.m5864b(new StringBuilder(), this.f52a, str);
        }
        return C2476a.m5814a(C2557b.m6224l(str, m33e()), this.f54c);
    }

    /* renamed from: c */
    private String m31c(String str, String str2) {
        Map<String, String> mapM33e = m33e();
        ((HashMap) mapM33e).put("Content-Type", "application/json; charset=utf-8");
        return C2476a.m5814a(C2557b.m6218f(this.f52a + str, str2, mapM33e).m6227a(), this.f54c);
    }

    /* renamed from: d */
    private String m32d(String str, Map<String, String> map, String str2) {
        Map<String, String> mapM33e = m33e();
        ((HashMap) mapM33e).put("Content-Type", "application/json; charset=utf-8");
        return C2476a.m5814a(C2557b.m6219g(str, map, mapM33e).m6227a(), str2);
    }

    /* renamed from: e */
    private Map<String, String> m33e() {
        String strM373a = C0043a.m373a(this.f59h);
        HashMap map = new HashMap();
        map.put("User-Agent", String.format("Dalvik/1.0.0 (Linux; U; Android 10; google Build/Pixel 3)", this.f58g));
        map.put("ua", strM373a);
        map.put("version", this.f58g);
        return map;
    }

    public String categoryContent(String str, String str2, boolean z, HashMap<String, String> map) {
        ArrayList arrayList = new ArrayList();
        try {
            JsonObject jsonObject = new JsonObject();
            jsonObject.addProperty("area", "");
            jsonObject.addProperty("rank", "按上新");
            jsonObject.addProperty("type", "");
            jsonObject.addProperty("year", "");
            jsonObject.addProperty("type_id", str);
            try {
                JSONArray jSONArrayOptJSONArray = new JSONObject(m31c("/api.php/v1.classify/content?page=" + str2, jsonObject.toString())).optJSONObject("data").optJSONArray("video_list");
                for (int i = 0; i < jSONArrayOptJSONArray.length(); i++) {
                    JSONObject jSONObjectOptJSONObject = jSONArrayOptJSONArray.optJSONObject(i);
                    arrayList.add(new C2514e(jSONObjectOptJSONObject.optString("vod_id"), jSONObjectOptJSONObject.optString("vod_name"), jSONObjectOptJSONObject.optString("vod_pic"), jSONObjectOptJSONObject.optString("vod_remarks") + "|" + jSONObjectOptJSONObject.optString("vod_score")));
                }
            } catch (Exception e) {
                e = e;
                e.printStackTrace();
                return C2512c.m5988n(arrayList);
            }
        } catch (Exception e2) {
            e = e2;
        }
        return C2512c.m5988n(arrayList);
    }

    public String detailContent(List<String> list) {
        C2514e c2514e = new C2514e();
        try {
            JSONObject jSONObjectOptJSONObject = new JSONObject(m30b("/api.php/v1.player/details?vod_id=" + list.get(0))).optJSONObject("data").optJSONObject("detail");
            SpiderDebug.log(jSONObjectOptJSONObject.toString());
            c2514e.m6020j(list.get(0));
            c2514e.m6021k(jSONObjectOptJSONObject.optString("vod_name"));
            c2514e.m6022l(jSONObjectOptJSONObject.optString("vod_pic"));
            c2514e.m6025o(jSONObjectOptJSONObject.optString("vod_remarks"));
            c2514e.m6018h(jSONObjectOptJSONObject.optString("vod_content"));
            c2514e.m6016f(jSONObjectOptJSONObject.optString("vod_actor"));
            c2514e.m6019i(jSONObjectOptJSONObject.optString("vod_director"));
            c2514e.m6015e(jSONObjectOptJSONObject.optString("vod_class"));
            ArrayList arrayList = new ArrayList();
            ArrayList arrayList2 = new ArrayList();
            JSONArray jSONArrayOptJSONArray = jSONObjectOptJSONObject.optJSONArray("play_url_list");
            int length = jSONArrayOptJSONArray.length();
            for (int i = 0; i < length; i++) {
                JSONObject jSONObjectOptJSONObject2 = jSONArrayOptJSONArray.optJSONObject(i);
                String strOptString = jSONObjectOptJSONObject2.optString("from");
                String strReplaceAll = jSONObjectOptJSONObject2.optString("show").replaceAll("\\(.*?\\)|（.*?）", "");
                JSONArray jSONArrayOptJSONArray2 = jSONObjectOptJSONObject2.optJSONArray("urls");
                ArrayList arrayList3 = new ArrayList();
                for (int i2 = 0; i2 < jSONArrayOptJSONArray2.length(); i2++) {
                    JSONObject jSONObjectOptJSONObject3 = jSONArrayOptJSONArray2.optJSONObject(i2);
                    arrayList3.add(jSONObjectOptJSONObject3.optString("name") + "$" + strOptString + "|" + jSONObjectOptJSONObject3.optString("url") + "|" + jSONObjectOptJSONObject3.optString("name") + "|" + jSONObjectOptJSONObject.optString("vod_name"));
                }
                arrayList2.add(strReplaceAll);
                arrayList.add(TextUtils.join("#", arrayList3));
            }
            c2514e.m6023m(TextUtils.join("$$$", arrayList2));
            c2514e.m6024n(TextUtils.join("$$$", arrayList));
        } catch (Exception e) {
            e.printStackTrace();
        }
        return C2512c.m5987m(c2514e);
    }

    public String homeContent(boolean z) {
        ArrayList arrayList = new ArrayList();
        ArrayList arrayList2 = new ArrayList();
        try {
            JSONArray jSONArrayOptJSONArray = new JSONObject(m30b("/api.php/v1.home/types")).optJSONObject("data").optJSONArray("types");
            for (int i = 1; i < jSONArrayOptJSONArray.length(); i++) {
                JSONObject jSONObjectOptJSONObject = jSONArrayOptJSONArray.optJSONObject(i);
                arrayList.add(new C2510a(jSONObjectOptJSONObject.optString("type_id"), jSONObjectOptJSONObject.optString("type_name")));
            }
            String strOptString = "";
            for (int i2 = 0; i2 < jSONArrayOptJSONArray.length(); i2++) {
                strOptString = jSONArrayOptJSONArray.optJSONObject(i2).optString("type_id");
                if (!strOptString.isEmpty()) {
                    break;
                }
            }
            JSONArray jSONArrayOptJSONArray2 = new JSONObject(m30b("/api.php/v1.home/data?type_id=" + strOptString)).optJSONObject("data").optJSONArray("banners");
            for (int i3 = 0; i3 < jSONArrayOptJSONArray2.length(); i3++) {
                JSONObject jSONObjectOptJSONObject2 = jSONArrayOptJSONArray2.optJSONObject(i3);
                arrayList2.add(new C2514e(jSONObjectOptJSONObject2.optString("vod_id"), jSONObjectOptJSONObject2.optString("vod_name"), jSONObjectOptJSONObject2.optString("vod_pic"), jSONObjectOptJSONObject2.optString("vod_remarks") + "|" + jSONObjectOptJSONObject2.optString("vod_score")));
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
        return C2512c.m5990p(arrayList, arrayList2);
    }

    public void init(Context context, String str) throws JSONException {
        try {
            if (TextUtils.isEmpty(str)) {
                return;
            }
            JSONObject jSONObject = new JSONObject(str);
            String strOptString = jSONObject.optString("url");
            this.f53b = jSONObject.optString("siteKey");
            this.f54c = jSONObject.optString("listKey");
            this.f55d = jSONObject.optString("parsesKey");
            if (TextUtils.isEmpty(strOptString)) {
                strOptString = jSONObject.optString("site");
                if (!TextUtils.isEmpty(strOptString)) {
                    HashMap map = new HashMap();
                    map.put("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36");
                    map.put("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8");
                    strOptString = new JSONArray(C2476a.m5814a(C2557b.m6224l(strOptString, map), this.f53b)).getString(0);
                }
            }
            this.f52a = strOptString;
            this.f56e = new HashMap();
            m29a();
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    /* JADX WARN: Type inference failed for: r1v8, types: [java.util.HashMap, java.util.Map<java.lang.String, java.lang.String>] */
    public String playerContent(String str, String str2, List<String> list) {
        String strM32d;
        try {
            String[] strArrSplit = str2.split("\\|");
            String str3 = strArrSplit[0];
            String str4 = strArrSplit[1];
            String str5 = strArrSplit[2];
            String str6 = Proxy.getUrl() + "?do=appdanmu&vodName=" + strArrSplit[3] + "&vodIndex=" + str5 + "&vodUrl=";
            if (C2476a.m5816a(str4)) {
                C2512c c2512c = new C2512c();
                c2512c.m6005u(str4);
                c2512c.m5994a(str6);
                return c2512c.toString();
            }
            String str7 = (String) this.f56e.get(str3);
            if (TextUtils.isEmpty(str7)) {
                return C2512c.m5986l("解析失败");
            }
            if (str7.startsWith("http")) {
                strM32d = C2557b.m6224l(str7 + str4, null);
            } else {
                String str8 = this.f52a + "/shark/api.php?action=parsevod";
                HashMap map = new HashMap();
                map.put("parse", str7);
                map.put("url", str4);
                map.put("matching", "");
                strM32d = m32d(str8, map, this.f55d);
            }
            String strOptString = new JSONObject(strM32d).optString("url");
            if (TextUtils.isEmpty(strOptString)) {
                return C2512c.m5986l("获取视频失败");
            }
            Map<String, String> mapM33e = m33e();
            ((HashMap) mapM33e).remove("Content-Type");
            C2512c c2512c2 = new C2512c();
            c2512c2.m6005u(strOptString);
            c2512c2.m5994a(str6);
            c2512c2.m5997e(mapM33e);
            return c2512c2.toString();
        } catch (Exception e) {
            e.printStackTrace();
            return "";
        }
    }

    public String searchContent(String str, boolean z) {
        ArrayList arrayList = new ArrayList();
        try {
            try {
                JSONArray jSONArrayOptJSONArray = new JSONObject(m30b("/api.php/v1.search/data?wd=" + URLEncoder.encode(str) + "&type_id=0&page=1")).optJSONObject("data").optJSONArray("search_data");
                for (int i = 0; i < jSONArrayOptJSONArray.length(); i++) {
                    JSONObject jSONObjectOptJSONObject = jSONArrayOptJSONArray.optJSONObject(i);
                    arrayList.add(new C2514e(jSONObjectOptJSONObject.optString("vod_id"), jSONObjectOptJSONObject.optString("vod_name"), jSONObjectOptJSONObject.optString("vod_pic"), jSONObjectOptJSONObject.optString("vod_remarks") + "|" + jSONObjectOptJSONObject.optString("vod_score")));
                }
            } catch (Exception e) {
                e = e;
                e.printStackTrace();
                return C2512c.m5988n(arrayList);
            }
        } catch (Exception e2) {
            e = e2;
        }
        return C2512c.m5988n(arrayList);
    }
}