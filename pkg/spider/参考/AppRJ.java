package com.github.catvod.spider;

import android.content.Context;
import android.text.TextUtils;
import com.github.catvod.crawler.Spider;
import com.github.catvod.crawler.SpiderDebug;
import com.github.catvod.spider.merge.p145a.C2476a;
import com.github.catvod.spider.merge.p146b.C2491h;
import com.github.catvod.spider.merge.p147c.C2510a;
import com.github.catvod.spider.merge.p147c.C2511b;
import com.github.catvod.spider.merge.p147c.C2512c;
import com.github.catvod.spider.merge.p147c.C2514e;
import com.github.catvod.spider.merge.p155k.C2557b;
import java.math.BigInteger;
import java.security.MessageDigest;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.Iterator;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import okhttp3.MultipartBody;
import okhttp3.OkHttpClient;
import okhttp3.Request;
import okhttp3.Response;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/* loaded from: classes.dex */
public class AppRJ extends Spider {

    /* renamed from: a */
    private String f51a;

    /* renamed from: a */
    public static String m27a(String str) {
        try {
            StringBuilder sb = new StringBuilder(new BigInteger(1, MessageDigest.getInstance("MD5").digest(str.getBytes("UTF-8"))).toString(16));
            while (sb.length() < 32) {
                sb.insert(0, "0");
            }
            return sb.toString().toLowerCase();
        } catch (Exception unused) {
            return "";
        }
    }

    /* renamed from: a */
    private String m28a(String str, Map<String, String> map) {
        try {
            String str2 = this.f51a + str;
            MultipartBody.Builder type = new MultipartBody.Builder().setType(MultipartBody.FORM);
            for (Map.Entry<String, String> entry : map.entrySet()) {
                type.addFormDataPart(entry.getKey(), entry.getValue());
            }
            Response responseExecute = new OkHttpClient().newCall(new Request.Builder().url(str2).post(type.build()).addHeader("User-Agent", "okhttp-okgo/jeasonlzy").build()).execute();
            if (!responseExecute.isSuccessful()) {
                return "";
            }
            String strString = responseExecute.body().string();
            SpiderDebug.log("result\r\n" + strString);
            return strString;
        } catch (Exception e) {
            SpiderDebug.log(e.toString());
            return "";
        }
    }

    public String categoryContent(String str, String str2, boolean z, HashMap<String, String> map) {
        String str3 = (System.currentTimeMillis() / 1000) + "";
        HashMap mapM5865c = C2491h.m5865c("timestamp", str3, "sign", m27a("7gp0bnd2sr85ydii2j32pcypscoc4w6c7g5spl" + str3));
        mapM5865c.put("type_id", str);
        mapM5865c.put("limit", "12");
        mapM5865c.put("page", str2);
        if (map != null && map.containsKey("area")) {
            mapM5865c.put("area", map.get("area"));
        }
        if (map != null && map.containsKey("class")) {
            mapM5865c.put("class", map.get("class"));
        }
        if (map != null && map.containsKey("lang")) {
            mapM5865c.put("lang", map.get("lang"));
        }
        if (map != null && map.containsKey("year")) {
            mapM5865c.put("year", map.get("year"));
        }
        JSONArray jSONArrayOptJSONArray = new JSONObject(m28a("/v3/home/type_search", mapM5865c)).optJSONObject("data").optJSONArray("list");
        ArrayList arrayList = new ArrayList();
        for (int i = 0; i < jSONArrayOptJSONArray.length(); i++) {
            JSONObject jSONObjectOptJSONObject = jSONArrayOptJSONArray.optJSONObject(i);
            String strOptString = jSONObjectOptJSONObject.optString("vod_pic");
            if (TextUtils.isEmpty(strOptString)) {
                strOptString = jSONObjectOptJSONObject.optString("vod_pic_thumb");
            }
            arrayList.add(new C2514e(jSONObjectOptJSONObject.optString("vod_id"), jSONObjectOptJSONObject.optString("vod_name"), strOptString, jSONObjectOptJSONObject.optString("vod_remarks")));
        }
        C2512c c2512c = new C2512c();
        c2512c.m6001i(Integer.valueOf(str2).intValue(), 0, 0, 0);
        c2512c.m6007w(arrayList);
        return c2512c.toString();
    }

    public String detailContent(List<String> list) throws JSONException {
        StringBuilder sb = new StringBuilder();
        sb.append(System.currentTimeMillis() / 1000);
        String str = "";
        sb.append("");
        String string = sb.toString();
        HashMap mapM5865c = C2491h.m5865c("timestamp", string, "sign", m27a("7gp0bnd2sr85ydii2j32pcypscoc4w6c7g5spl" + string));
        mapM5865c.put("vod_id", list.get(0));
        JSONObject jSONObjectOptJSONObject = new JSONObject(m28a("/v3/home/vod_details", mapM5865c)).optJSONObject("data");
        C2514e c2514e = new C2514e();
        c2514e.m6020j(list.get(0));
        c2514e.m6021k(jSONObjectOptJSONObject.optString("vod_name"));
        String strOptString = jSONObjectOptJSONObject.optString("vod_pic");
        if (TextUtils.isEmpty(strOptString)) {
            strOptString = jSONObjectOptJSONObject.optString("vod_pic_thumb");
        }
        c2514e.m6022l(strOptString);
        c2514e.m6025o(jSONObjectOptJSONObject.optString("vod_remarks"));
        c2514e.m6018h(jSONObjectOptJSONObject.optString("vod_content"));
        c2514e.m6027q(jSONObjectOptJSONObject.optString("vod_year"));
        c2514e.m6016f(jSONObjectOptJSONObject.optString("vod_actor"));
        c2514e.m6019i(jSONObjectOptJSONObject.optString("vod_director"));
        c2514e.m6026p(jSONObjectOptJSONObject.optString("vod_class"));
        ArrayList arrayList = new ArrayList();
        ArrayList arrayList2 = new ArrayList();
        JSONArray jSONArrayOptJSONArray = jSONObjectOptJSONObject.optJSONArray("vod_play_list");
        int i = 0;
        while (i < jSONArrayOptJSONArray.length()) {
            ArrayList arrayList3 = new ArrayList();
            JSONObject jSONObjectOptJSONObject2 = jSONArrayOptJSONArray.optJSONObject(i);
            String str2 = "name";
            String string2 = jSONObjectOptJSONObject2.getString("name");
            String strOptString2 = jSONObjectOptJSONObject2.optString("ua");
            JSONArray jSONArrayOptJSONArray2 = jSONObjectOptJSONObject2.optJSONArray("urls");
            JSONArray jSONArrayOptJSONArray3 = jSONObjectOptJSONObject2.optJSONArray("parse_urls");
            int i2 = 0;
            String string3 = str;
            while (i2 < jSONArrayOptJSONArray3.length()) {
                StringBuilder sbM5815a = C2476a.m5815a(string3);
                sbM5815a.append(jSONArrayOptJSONArray3.optString(i2));
                sbM5815a.append("@");
                i2++;
                string3 = sbM5815a.toString();
            }
            int i3 = 0;
            while (i3 < jSONArrayOptJSONArray2.length()) {
                JSONObject jSONObjectOptJSONObject3 = jSONArrayOptJSONArray2.optJSONObject(i3);
                StringBuilder sb2 = new StringBuilder();
                sb2.append(jSONObjectOptJSONObject3.optString(str2));
                sb2.append("$");
                String str3 = string3;
                sb2.append(str3);
                sb2.append("|");
                sb2.append(jSONObjectOptJSONObject3.optString("url"));
                sb2.append("|");
                sb2.append(strOptString2);
                sb2.append("|");
                sb2.append(jSONObjectOptJSONObject.optString("vod_name"));
                sb2.append("|");
                sb2.append(jSONObjectOptJSONObject3.optString("nid"));
                arrayList3.add(sb2.toString());
                i3++;
                jSONArrayOptJSONArray = jSONArrayOptJSONArray;
                string3 = str3;
                str2 = str2;
            }
            arrayList2.add(string2);
            arrayList.add(TextUtils.join("#", arrayList3));
            i++;
            str = string3;
        }
        c2514e.m6023m(TextUtils.join("$$$", arrayList2));
        c2514e.m6024n(TextUtils.join("$$$", arrayList));
        return C2512c.m5987m(c2514e);
    }

    public String homeContent(boolean z) {
        Iterator<String> it;
        try {
            ArrayList arrayList = new ArrayList();
            LinkedHashMap linkedHashMap = new LinkedHashMap();
            String str = (System.currentTimeMillis() / 1000) + "";
            String strM27a = m27a("7gp0bnd2sr85ydii2j32pcypscoc4w6c7g5spl" + str);
            HashMap map = new HashMap();
            map.put("timestamp", str);
            map.put("sign", strM27a);
            JSONArray jSONArrayOptJSONArray = new JSONObject(m28a("/v3/type/top_type", map)).optJSONObject("data").optJSONArray("list");
            int i = 0;
            while (i < jSONArrayOptJSONArray.length()) {
                JSONObject jSONObjectOptJSONObject = jSONArrayOptJSONArray.optJSONObject(i);
                arrayList.add(new C2510a(jSONObjectOptJSONObject.optString("type_id"), jSONObjectOptJSONObject.optString("type_name")));
                ArrayList arrayList2 = new ArrayList();
                Iterator<String> itKeys = jSONObjectOptJSONObject.keys();
                while (itKeys.hasNext()) {
                    String next = itKeys.next();
                    String str2 = next.equals("extend") ? "类型" : next.equals("area") ? "地区" : next.equals("year") ? "年份" : next.equals("lang") ? "语言" : "";
                    if (!TextUtils.isEmpty(str2)) {
                        JSONArray jSONArrayOptJSONArray2 = jSONObjectOptJSONObject.optJSONArray(next);
                        ArrayList arrayList3 = new ArrayList();
                        JSONArray jSONArray = jSONArrayOptJSONArray;
                        int i2 = 0;
                        while (i2 < jSONArrayOptJSONArray2.length()) {
                            if (jSONArrayOptJSONArray2.optString(i2).length() > 1) {
                                it = itKeys;
                                arrayList3.add(new C2511b.a(jSONArrayOptJSONArray2.optString(i2), jSONArrayOptJSONArray2.optString(i2)));
                            } else {
                                it = itKeys;
                            }
                            i2++;
                            itKeys = it;
                        }
                        Iterator<String> it2 = itKeys;
                        if (arrayList3.size() > 1) {
                            arrayList2.add(new C2511b(next.replace("extend", "class"), str2, arrayList3));
                        }
                        jSONArrayOptJSONArray = jSONArray;
                        itKeys = it2;
                    }
                }
                linkedHashMap.put(jSONObjectOptJSONObject.optString("type_id"), arrayList2);
                i++;
                jSONArrayOptJSONArray = jSONArrayOptJSONArray;
            }
            return C2512c.m5991q(arrayList, new ArrayList(), linkedHashMap);
        } catch (Exception e) {
            SpiderDebug.log(e.toString());
            return "";
        }
    }

    public void init(Context context, String str) {
        try {
            this.f51a = new JSONObject(str).getString("url");
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public String playerContent(String str, String str2, List<String> list) {
        try {
            String[] strArrSplit = str2.split("\\|");
            if (strArrSplit.length == 5) {
                strArrSplit = (strArrSplit[0] + "|" + strArrSplit[1] + "|" + strArrSplit[2] + "||" + strArrSplit[3] + "|" + strArrSplit[4]).split("\\|");
            }
            String str3 = strArrSplit[0];
            String strOptString = strArrSplit[1];
            String strOptString2 = strArrSplit[2];
            String str4 = strArrSplit[3];
            String str5 = strArrSplit[4];
            String str6 = strArrSplit[5];
            if (!TextUtils.isEmpty(str3)) {
                for (String str7 : str3.split("@")) {
                    if (!TextUtils.isEmpty(str7)) {
                        HashMap map = new HashMap();
                        map.put("Referer", "");
                        String str8 = (System.currentTimeMillis() / 1000) + "";
                        JSONObject jSONObject = new JSONObject(C2557b.m6224l(str7 + strOptString + "&sign=" + m27a("7gp0bnd2sr85ydii2j32pcypscoc4w6c7g5spl" + str8) + "&timestamp=" + str8, map));
                        strOptString = jSONObject.optString("url");
                        strOptString2 = jSONObject.optString("UA", strOptString2);
                        if (C2476a.m5816a(strOptString)) {
                            break;
                        }
                    }
                }
            }
            if (!strOptString.startsWith("http")) {
                return "";
            }
            String str9 = Proxy.getUrl() + "?do=appdanmu&vodName=" + str5 + "&vodIndex=" + str6 + "&vodUrl=";
            HashMap map2 = new HashMap();
            if (!TextUtils.isEmpty(strOptString2)) {
                map2.put("User-Agent", strOptString2);
            }
            C2512c c2512c = new C2512c();
            c2512c.m6002j();
            c2512c.m6005u(strOptString);
            c2512c.m5994a(str9);
            return c2512c.toString();
        } catch (Exception unused) {
            return "";
        }
    }

    public String searchContent(String str, boolean z) {
        String str2 = (System.currentTimeMillis() / 1000) + "";
        HashMap mapM5865c = C2491h.m5865c("timestamp", str2, "sign", m27a("7gp0bnd2sr85ydii2j32pcypscoc4w6c7g5spl" + str2));
        mapM5865c.put("keyword", str);
        mapM5865c.put("limit", "12");
        mapM5865c.put("page", "1");
        JSONArray jSONArrayOptJSONArray = new JSONObject(m28a("/v3/home/search", mapM5865c)).optJSONObject("data").optJSONArray("list");
        ArrayList arrayList = new ArrayList();
        for (int i = 0; i < jSONArrayOptJSONArray.length(); i++) {
            JSONObject jSONObjectOptJSONObject = jSONArrayOptJSONArray.optJSONObject(i);
            String strOptString = jSONObjectOptJSONObject.optString("vod_pic");
            if (TextUtils.isEmpty(strOptString)) {
                strOptString = jSONObjectOptJSONObject.optString("vod_pic_thumb");
            }
            arrayList.add(new C2514e(jSONObjectOptJSONObject.optString("vod_id"), jSONObjectOptJSONObject.optString("vod_name"), strOptString, jSONObjectOptJSONObject.optString("vod_remarks")));
        }
        return C2512c.m5988n(arrayList);
    }
}