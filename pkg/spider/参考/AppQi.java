package com.github.catvod.spider;

import android.content.Context;
import android.text.TextUtils;
import android.util.Base64;
import android.util.Log;
import com.github.catvod.crawler.Spider;
import com.github.catvod.spider.merge.p147c.C2510a;
import com.github.catvod.spider.merge.p147c.C2512c;
import com.github.catvod.spider.merge.p147c.C2514e;
import com.github.catvod.spider.merge.p147c.C2515f;
import com.github.catvod.spider.merge.p147c.C2516g;
import com.github.catvod.spider.merge.p155k.C2557b;
import com.github.catvod.spider.merge.p157m.C2577a;
import com.google.gson.Gson;
import com.google.gson.JsonObject;
import java.io.IOException;
import java.io.UnsupportedEncodingException;
import java.net.HttpURLConnection;
import java.net.URL;
import java.net.URLEncoder;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import okhttp3.MediaType;
import okhttp3.Request;
import okhttp3.RequestBody;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/* loaded from: classes.dex */
public class AppQi extends Spider {

    /* renamed from: f */
    private static Map<String, Boolean> f44f = new HashMap();

    /* renamed from: a */
    private String f45a;

    /* renamed from: b */
    private String f46b;

    /* renamed from: c */
    private String f47c;

    /* renamed from: d */
    private String f48d;

    /* renamed from: e */
    private String f49e;

    /* renamed from: f */
    private String f50f;

    static {
        Pattern.compile("data=([^&]*)");
    }

    /* renamed from: a */
    private String m24a(String str, String str2) {
        try {
            String strValueOf = String.valueOf(System.currentTimeMillis() / 1000);
            Map<String, String> mapM25b = m25b();
            HashMap map = (HashMap) mapM25b;
            map.put("Content-Type", "application/x-www-form-urlencoded");
            map.put("app-user-device-id", this.f48d);
            map.put("app-version-code", this.f49e);
            map.put("app-api-verify-time", strValueOf);
            map.put("app-ui-mode", "light");
            return C2577a.m6286a(new JSONObject(C2557b.m6218f(this.f45a + "/api.php" + str, str2, mapM25b).m6227a()).getString("data"), this.f46b, this.f47c);
        } catch (Exception e) {
            e.printStackTrace();
            return "";
        }
    }

    /* renamed from: b */
    private Map<String, String> m25b() {
        HashMap map = new HashMap();
        map.put("User-Agent", TextUtils.isEmpty(this.f50f) ? "okhttp/3.14.9" : this.f50f);
        return map;
    }

    /* renamed from: c */
    private String m26c(String str) throws JSONException {
        try {
            String strValueOf = String.valueOf(System.currentTimeMillis() / 1000);
            return new JSONObject((String) ((Map) new Gson().fromJson(C2577a.m6286a(new JSONObject(C2557b.m6213a().newCall(new Request.Builder().url(this.f45a + "/api.php/qijiappapi.index/vodParse").method("POST", RequestBody.create(MediaType.parse("application/x-www-form-urlencoded"), str)).addHeader("User-Agent", this.f50f).addHeader("Connection", "Keep-Alive").addHeader("Content-Type", "application/x-www-form-urlencoded").addHeader("app-version-code", this.f49e).addHeader("app-ui-mode", "light").addHeader("app-user-device-id", this.f48d).addHeader("app-api-verify-time", strValueOf).addHeader("app-api-verify-sign", Base64.encodeToString(C2577a.m6297l(strValueOf, this.f46b, this.f47c), 2)).build()).execute().body().string()).getString("data"), this.f46b, this.f47c), Map.class)).get("json")).getString("url");
        } catch (Exception e) {
            e.printStackTrace();
            return "";
        }
    }

    private C2516g createFilterItem(String str, JSONArray jSONArray) {
        ArrayList arrayList = new ArrayList();
        for (int i = 0; i < jSONArray.length(); i++) {
            String strOptString = jSONArray.optString(i);
            C2515f c2515f = new C2515f();
            c2515f.m6028c(strOptString);
            c2515f.m6029d(strOptString);
            arrayList.add(c2515f);
        }
        C2516g c2516g = new C2516g();
        if ("sort".equals(str)) {
            str = "by";
        }
        c2516g.m6032a(str);
        if ("class".equals(str)) {
            c2516g.m6034b("类型");
        } else if ("lang".equals(str)) {
            c2516g.m6034b("语言");
        } else if ("area".equals(str)) {
            c2516g.m6034b("地区");
        } else if ("year".equals(str)) {
            c2516g.m6034b("年份");
        }
        if ("sort".equals(str)) {
            c2516g.m6034b("排序");
        }
        c2516g.m6033a(arrayList);
        return c2516g;
    }

    private boolean isUrlValid(String str) throws IOException {
        try {
            HttpURLConnection httpURLConnection = (HttpURLConnection) new URL(str).openConnection();
            httpURLConnection.setInstanceFollowRedirects(true);
            httpURLConnection.setRequestMethod("HEAD");
            httpURLConnection.setConnectTimeout(10000);
            httpURLConnection.setReadTimeout(10000);
            int responseCode = httpURLConnection.getResponseCode();
            return responseCode == 200 || responseCode == 302 || responseCode == 301;
        } catch (Exception e) {
            Log.e("AppQi", "URL validation failed: ", e);
            return false;
        }
    }

    public String categoryContent(String str, String str2, boolean z, HashMap<String, String> map) {
        List<C2514e> arrayList = new ArrayList<>();
        try {
            JsonObject jsonObject = new JsonObject();
            jsonObject.addProperty("type_id", str);
            if (map != null) {
                if (map.containsKey("class")) {
                    String str3 = map.get("class");
                    if (!str3.isEmpty()) {
                        jsonObject.addProperty("class", str3);
                    }
                }
                if (map.containsKey("lang")) {
                    String str4 = map.get("lang");
                    if (!str4.isEmpty()) {
                        jsonObject.addProperty("lang", str4);
                    }
                }
                if (map.containsKey("area")) {
                    String str5 = map.get("area");
                    if (!str5.isEmpty()) {
                        jsonObject.addProperty("area", str5);
                    }
                }
                if (map.containsKey("year")) {
                    String str6 = map.get("year");
                    if (!str6.isEmpty()) {
                        jsonObject.addProperty("year", str6);
                    }
                }
                if (map.containsKey("by")) {
                    String str7 = map.get("by");
                    if (!str7.isEmpty()) {
                        jsonObject.addProperty("sort", str7);
                    }
                }
            }
            jsonObject.addProperty("page", str2);
            arrayList = parseVodList(new JSONObject(m24a("/qijiappapi.index/typeFilterVodList?page=" + jsonObject.get("page").getAsString(), jsonObject.toString())).optJSONArray("recommend_list"));
        } catch (Exception e) {
            e.printStackTrace();
        }
        return C2512c.m5988n(arrayList);
    }

    public String detailContent(List<String> list) {
        C2514e c2514e;
        C2514e c2514e2;
        String str;
        String str2 = "player_info";
        String str3 = "$$$";
        C2514e c2514e3 = new C2514e();
        try {
            JsonObject jsonObject = new JsonObject();
            jsonObject.addProperty("vod_id", list.get(0));
            JSONObject jSONObject = new JSONObject(m24a("/qijiappapi.index/vodDetail", jsonObject.toString()));
            JSONObject jSONObjectOptJSONObject = jSONObject.optJSONObject("vod");
            c2514e3.m6020j(list.get(0));
            c2514e3.m6021k(jSONObjectOptJSONObject.optString("vod_name"));
            c2514e3.m6022l(jSONObjectOptJSONObject.optString("vod_pic"));
            c2514e3.m6025o(jSONObjectOptJSONObject.optString("vod_remarks"));
            c2514e3.m6018h(jSONObjectOptJSONObject.optString("vod_content"));
            c2514e3.m6016f(jSONObjectOptJSONObject.optString("vod_actor"));
            c2514e3.m6019i(jSONObjectOptJSONObject.optString("vod_director"));
            c2514e3.m6015e(jSONObjectOptJSONObject.optString("vod_class"));
            ArrayList arrayList = new ArrayList();
            ArrayList arrayList2 = new ArrayList();
            JSONArray jSONArrayOptJSONArray = jSONObject.optJSONArray("vod_play_list");
            jSONArrayOptJSONArray.length();
            int i = 0;
            while (i < jSONArrayOptJSONArray.length()) {
                JSONObject jSONObjectOptJSONObject2 = jSONArrayOptJSONArray.optJSONObject(i);
                String strOptString = jSONObjectOptJSONObject2.optJSONObject(str2).optString("show");
                String strOptString2 = jSONObjectOptJSONObject2.optJSONObject(str2).optString("parse");
                JSONArray jSONArrayOptJSONArray2 = jSONObjectOptJSONObject2.optJSONArray("urls");
                ArrayList arrayList3 = new ArrayList();
                int i2 = 0;
                while (i2 < jSONArrayOptJSONArray2.length()) {
                    JSONObject jSONObjectOptJSONObject3 = jSONArrayOptJSONArray2.optJSONObject(i2);
                    String str4 = str2;
                    String strOptString3 = jSONObjectOptJSONObject3.optString("url");
                    JSONArray jSONArray = jSONArrayOptJSONArray;
                    String strOptString4 = jSONObjectOptJSONObject3.optString("parse_api_url");
                    JSONArray jSONArray2 = jSONArrayOptJSONArray2;
                    String strOptString5 = jSONObjectOptJSONObject3.optString("token");
                    c2514e2 = c2514e3;
                    try {
                        String strOptString6 = jSONObjectOptJSONObject3.optString("name");
                        String str5 = str3;
                        int i3 = i;
                        ArrayList arrayList4 = arrayList;
                        if (strOptString4.matches("^https?://.*")) {
                            str = strOptString6 + "$" + strOptString4 + "|" + jSONObjectOptJSONObject.optString("vod_name") + "|" + jSONObjectOptJSONObject3.optString("nid");
                        } else {
                            str = strOptString6 + "$parse_api=" + strOptString2 + "&url=" + Base64.encodeToString(C2577a.m6297l(strOptString3, this.f46b, this.f47c), 2) + "&token=" + strOptString5 + "|" + jSONObjectOptJSONObject.optString("vod_name") + "|" + jSONObjectOptJSONObject3.optString("nid");
                        }
                        arrayList3.add(str);
                        i2++;
                        jSONArrayOptJSONArray = jSONArray;
                        str2 = str4;
                        jSONArrayOptJSONArray2 = jSONArray2;
                        c2514e3 = c2514e2;
                        str3 = str5;
                        i = i3;
                        arrayList = arrayList4;
                    } catch (Exception e) {
                        e = e;
                        c2514e = c2514e2;
                        e.printStackTrace();
                        return C2512c.m5987m(c2514e);
                    }
                }
                ArrayList arrayList5 = arrayList;
                arrayList2.add(strOptString);
                arrayList5.add(TextUtils.join("#", arrayList3));
                i++;
                jSONArrayOptJSONArray = jSONArrayOptJSONArray;
                arrayList = arrayList5;
                str2 = str2;
                c2514e3 = c2514e3;
                str3 = str3;
            }
            ArrayList arrayList6 = arrayList;
            c2514e2 = c2514e3;
            String str6 = str3;
            c2514e = c2514e2;
            try {
                c2514e.m6023m(TextUtils.join(str6, arrayList2));
                c2514e.m6024n(TextUtils.join(str6, arrayList6));
            } catch (Exception e2) {
                e = e2;
                e.printStackTrace();
                return C2512c.m5987m(c2514e);
            }
        } catch (Exception e3) {
            e = e3;
            c2514e = c2514e3;
        }
        return C2512c.m5987m(c2514e);
    }

    public String edu(String str) throws UnsupportedEncodingException {
        Matcher matcher = Pattern.compile("(url=)(.*?)(?=&token)(&token)").matcher(str);
        StringBuffer stringBuffer = new StringBuffer();
        while (matcher.find()) {
            try {
                matcher.appendReplacement(stringBuffer, matcher.group(1) + URLEncoder.encode(matcher.group(2), "UTF-8") + matcher.group(3));
            } catch (Exception e) {
                e.printStackTrace();
                return str;
            }
        }
        matcher.appendTail(stringBuffer);
        return stringBuffer.toString();
    }

    public String eduAesDecode(String str) {
        Matcher matcher = Pattern.compile("(&url=)(.*?)(?=&token)(&token)").matcher(str);
        StringBuffer stringBuffer = new StringBuffer();
        while (matcher.find()) {
            try {
                matcher.appendReplacement(stringBuffer, matcher.group(1) + C2577a.m6286a(matcher.group(2), this.f46b, this.f47c) + matcher.group(3));
            } catch (Exception e) {
                e.printStackTrace();
                return str;
            }
        }
        matcher.appendTail(stringBuffer);
        return stringBuffer.toString();
    }

    public String homeContent(boolean z) throws JSONException {
        JSONArray jSONArrayOptJSONArray;
        ArrayList arrayList = new ArrayList();
        List<C2514e> arrayList2 = new ArrayList<>();
        LinkedHashMap linkedHashMap = new LinkedHashMap();
        try {
            JSONObject jSONObject = new JSONObject(m24a("/qijiappapi.index/initV120", new JsonObject().toString()));
            JSONArray jSONArrayOptJSONArray2 = jSONObject.optJSONArray("recommend_list");
            JSONArray jSONArrayOptJSONArray3 = jSONObject.optJSONArray("type_list");
            for (int i = 0; i < jSONArrayOptJSONArray3.length(); i++) {
                JSONObject jSONObject2 = jSONArrayOptJSONArray3.getJSONObject(i);
                String string = jSONObject2.getString("type_id");
                String string2 = jSONObject2.getString("type_name");
                if (!"伦理".equals(string2) && !"福利".equals(string2) && !"小影院".equals(string2)) {
                    arrayList.add(new C2510a(string, string2));
                    JSONArray jSONArrayOptJSONArray4 = jSONObject2.optJSONArray("filter_type_list");
                    if (jSONArrayOptJSONArray4 != null) {
                        ArrayList arrayList3 = new ArrayList();
                        for (int i2 = 0; i2 < jSONArrayOptJSONArray4.length(); i2++) {
                            JSONObject jSONObject3 = jSONArrayOptJSONArray4.getJSONObject(i2);
                            String strOptString = jSONObject3.optString("name");
                            if (("class".equals(strOptString) || "area".equals(strOptString) || "lang".equals(strOptString) || "year".equals(strOptString) || "sort".equals(strOptString)) && (jSONArrayOptJSONArray = jSONObject3.optJSONArray("list")) != null) {
                                arrayList3.add(createFilterItem(strOptString, jSONArrayOptJSONArray));
                            }
                        }
                        linkedHashMap.put(string, arrayList3);
                    }
                }
            }
            arrayList2 = parseVodList(jSONArrayOptJSONArray2);
        } catch (Exception e) {
            e.printStackTrace();
        }
        return C2512c.m5991q(arrayList, arrayList2, linkedHashMap);
    }

    public void init(Context context, String str) {
        try {
            JSONObject jSONObject = new JSONObject(str);
            String strOptString = jSONObject.optString("url", "");
            if (TextUtils.isEmpty(strOptString)) {
                strOptString = C2557b.m6224l(jSONObject.optString("site"), new HashMap());
                if (!TextUtils.isEmpty(strOptString)) {
                    String[] strArrSplit = strOptString.split("\n");
                    int length = strArrSplit.length;
                    int i = 0;
                    while (true) {
                        if (i >= length) {
                            break;
                        }
                        String strTrim = strArrSplit[i].trim();
                        if (!TextUtils.isEmpty(strTrim) && isUrlValid(strTrim)) {
                            Log.i("AppQi", "Using valid URL: " + strTrim);
                            strOptString = strTrim;
                            break;
                        }
                        i++;
                    }
                } else {
                    Log.e("AppQi", "Both url and site are invalid!");
                }
            }
            this.f45a = strOptString;
            this.f46b = jSONObject.optString("dataKey");
            this.f47c = jSONObject.optString("dataIv");
            this.f48d = jSONObject.optString("deviceId");
            this.f49e = jSONObject.optString("version");
            this.f50f = jSONObject.optString("ua");
            f44f = Init.getKeywordsMap();
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public List<C2514e> parseVodList(JSONArray jSONArray) throws JSONException {
        ArrayList arrayList = new ArrayList();
        int i = 0;
        while (true) {
            try {
                jSONArray.getClass();
                if (i >= jSONArray.length()) {
                    break;
                }
                JSONObject jSONObject = jSONArray.getJSONObject(i);
                String strOptString = jSONObject.optString("vod_name");
                if (f44f.isEmpty() || !f44f.containsKey(strOptString)) {
                    arrayList.add(new C2514e(jSONObject.optString("vod_id"), strOptString, jSONObject.optString("vod_pic"), jSONObject.optString("vod_remarks")));
                }
                i++;
            } catch (Exception unused) {
            }
        }
        return arrayList;
    }

    /* JADX WARN: Multi-variable type inference failed */
    /* JADX WARN: Type inference failed for: r1v5, types: [java.util.regex.Pattern] */
    /* JADX WARN: Type inference failed for: r5v0, types: [com.github.catvod.spider.AppQi] */
    /* JADX WARN: Type inference failed for: r5v1, types: [java.lang.CharSequence] */
    /* JADX WARN: Type inference failed for: r5v2, types: [java.lang.String] */
    public String playerContent(String str, String str2, List<String> list) {
        try {
            String[] strArrSplit = str2.split("\\|");
            String strGroup = strArrSplit[0];
            String str3 = Proxy.getUrl() + "?do=appdanmu&vodName=" + strArrSplit[1] + "&vodIndex=" + strArrSplit[2] + "&vodUrl=";
            Map<String, String> mapM25b = m25b();
            ((HashMap) mapM25b).put("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36");
            if (strGroup.matches("^https?://.*")) {
                try {
                } catch (JSONException unused) {
                    Matcher matcher = Pattern.compile("\"url\"\\s*:\\s*\"([^\"]+)\"").matcher(this);
                    if (matcher.find()) {
                        strGroup = matcher.group(1);
                    }
                }
                if (strGroup.contains("?url=") || strGroup.contains("?key=")) {
                    this = C2557b.m6224l(strGroup, m25b());
                    strGroup = new JSONObject((String) this).optString("url");
                    C2512c c2512c = new C2512c();
                    c2512c.m6005u(strGroup);
                    c2512c.m5994a(str3);
                    c2512c.m5997e(mapM25b);
                    return c2512c.toString();
                }
            }
            if (strGroup.matches(".*(m3u8|mp4|mkv).*")) {
                C2512c c2512c2 = new C2512c();
                c2512c2.m6005u(strGroup);
                c2512c2.m5994a(str3);
                c2512c2.m5997e(m25b());
                return c2512c2.toString();
            }
            if (strGroup.contains("?url=") || strGroup.contains("?key=") || strGroup.contains("html")) {
                strGroup = eduAesDecode(strGroup);
                Matcher matcher2 = Pattern.compile("(parse_api=)(.*?)(?=&token)(&token)").matcher(strGroup);
                if (matcher2.find()) {
                    String strOptString = new JSONObject(C2557b.m6224l(matcher2.group(2), null)).optJSONObject("data").optString("url");
                    if (!strOptString.isEmpty()) {
                        C2512c c2512c3 = new C2512c();
                        c2512c3.m6005u(strOptString);
                        c2512c3.m5994a(str3);
                        c2512c3.m5997e(mapM25b);
                        return c2512c3.toString();
                    }
                    String strM6214b = C2557b.m6214b(strOptString, m25b());
                    C2512c c2512c4 = new C2512c();
                    c2512c4.m6005u(strM6214b);
                    c2512c4.m5994a(str3);
                    c2512c4.m5997e(mapM25b);
                    return c2512c4.toString();
                }
            }
            String strM26c = m26c(edu(strGroup));
            if (!strM26c.isEmpty()) {
                C2512c c2512c5 = new C2512c();
                c2512c5.m6005u(strM26c);
                c2512c5.m5994a(str3);
                c2512c5.m5997e(mapM25b);
                return c2512c5.toString();
            }
            String strM6214b2 = C2557b.m6214b(strM26c, m25b());
            C2512c c2512c6 = new C2512c();
            c2512c6.m6005u(strM6214b2);
            c2512c6.m5994a(str3);
            c2512c6.m5997e(mapM25b);
            return c2512c6.toString();
        } catch (Exception e) {
            e.printStackTrace();
            return "";
        }
    }

    public String searchContent(String str, boolean z) {
        List<C2514e> arrayList = new ArrayList<>();
        try {
            JsonObject jsonObject = new JsonObject();
            jsonObject.addProperty("type_id", 0);
            jsonObject.addProperty("keywords", str);
            jsonObject.addProperty("page", 1);
            arrayList = parseVodList(new JSONObject(m24a("/qijiappapi.index/searchList", jsonObject.toString())).optJSONArray("search_list"));
        } catch (Exception e) {
            e.printStackTrace();
        }
        return C2512c.m5988n(arrayList);
    }
}