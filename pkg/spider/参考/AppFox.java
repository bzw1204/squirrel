package com.github.catvod.spider;

import android.content.Context;
import android.text.TextUtils;
import com.github.catvod.crawler.Spider;
import com.github.catvod.spider.merge.p032AC.C1254d;
import com.github.catvod.spider.merge.p073FM.p104c.C2104g;
import java.net.URLEncoder;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.Iterator;
import java.util.List;
import java.util.Map;
import java.util.regex.Pattern;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/* loaded from: classes.dex */
public class AppFox extends Spider {

    /* renamed from: a */
    public static String f14a;
    private static String vodPlayUrl;
    private static String vodname;

    /* renamed from: a */
    private final Map<String, String> f15a = new HashMap<String, String>() { // from class: com.github.catvod.spider.AppFox.1
        {
            put("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36");
            put("Connection", "Keep-Alive");
            put("Accept-Language", "zh-CN,zh;q=0.8");
            put("Cache-Control", "no-cache");
        }
    };

    /* renamed from: b */
    private int f16b = 5;

    /* renamed from: c */
    private int f17c = 1;

    /* renamed from: d */
    private final HashMap f18d = new HashMap();

    /* renamed from: e */
    private final HashMap f19e = new HashMap();

    /* renamed from: f */
    private final HashMap f20f = new HashMap();

    /* renamed from: g */
    private String f21g = "";

    /* renamed from: h */
    private String f22h = "";

    /* renamed from: i */
    private final ArrayList f23i = new ArrayList();

    /* renamed from: j */
    private int f24j = 0;

    /* renamed from: k */
    private int f25k = 1;

    /* renamed from: l */
    private String f26l = "";

    /* renamed from: m */
    private final Pattern f27m = Pattern.compile("https?://.*\\.(m3u8|mp4|flv|mkv)");

    /* renamed from: a */
    private static void m12a(JSONObject jSONObject, JSONObject jSONObject2) throws JSONException {
        HashMap<String, String> map = new HashMap<String, String>() { // from class: com.github.catvod.spider.AppFox.2
            {
                put("class", "类型");
                put("area", "地区");
                put("lang", "语言");
                put("year", "年份");
                put("sort", "排序");
            }
        };
        JSONArray jSONArray = new JSONArray();
        JSONArray jSONArrayOptJSONArray = jSONObject.optJSONArray("filter_type_list");
        if (jSONArrayOptJSONArray == null) {
            return;
        }
        for (int i = 0; i < jSONArrayOptJSONArray.length(); i++) {
            JSONObject jSONObject3 = jSONArrayOptJSONArray.getJSONObject(i);
            String string = jSONObject3.getString("name");
            JSONArray jSONArrayOptJSONArray2 = jSONObject3.optJSONArray("list");
            if (jSONArrayOptJSONArray2 != null && jSONArrayOptJSONArray2.length() != 0) {
                JSONArray jSONArray2 = new JSONArray();
                for (int i2 = 0; i2 < jSONArrayOptJSONArray2.length(); i2++) {
                    String string2 = jSONArrayOptJSONArray2.getString(i2);
                    jSONArray2.put(new JSONObject().put("n", string2).put("v", string2));
                }
                String str = map.containsKey(string) ? map.get(string) : string;
                if ("sort".equals(string)) {
                    string = "by";
                }
                JSONObject jSONObject4 = new JSONObject();
                jSONObject4.put("key", string);
                jSONObject4.put("name", str);
                jSONObject4.put("value", jSONArray2);
                jSONArray.put(jSONObject4);
            }
        }
        String string3 = jSONObject.getString("type_id");
        if (jSONArray.length() > 0) {
            jSONObject2.put(string3, jSONArray);
        }
    }

    /* JADX WARN: Multi-variable type inference failed */
    /* JADX WARN: Type inference failed for: r1v3, types: [java.lang.CharSequence, java.lang.String] */
    /* JADX WARN: Type inference failed for: r1v6 */
    /* JADX WARN: Type inference failed for: r1v7 */
    /* JADX WARN: Type inference failed for: r3v3, types: [java.lang.StringBuilder] */
    /* JADX WARN: Type inference failed for: r8v2, types: [java.lang.String[]] */
    /* JADX WARN: Type inference failed for: r8v3, types: [java.lang.CharSequence, java.lang.Object, java.lang.String] */
    /* JADX WARN: Type inference failed for: r9v4 */
    public static String addDanmaku(String str) throws JSONException {
        try {
            JSONObject jSONObject = new JSONObject(str);
            String[] strArrSplit = f14a.split("@", 2);
            String str2 = strArrSplit.length >= 2 ? strArrSplit[1] : "";
            String str3 = vodname;
            String str4 = vodPlayUrl;
            String strSubstring = "";
            if (!TextUtils.isEmpty(str2) && !TextUtils.isEmpty(str4)) {
                for (String str5 : str4.split("#")) {
                    ?? Split = str5.split("\\$");
                    if (Split.length >= 2) {
                        ?? r9 = Split[0];
                        ?? r8 = Split[1];
                        if (!TextUtils.isEmpty(r8) && (str2.equals(r8) || str2.contains(r8) || r8.contains(str2))) {
                            strSubstring = r9;
                            break;
                        }
                    }
                }
            }
            if (!TextUtils.isEmpty(strSubstring)) {
                String strReplace = strSubstring.replace("第", "").replace("集", "");
                int length = strReplace.length();
                int i = 0;
                while (i < length && strReplace.charAt(i) == '0') {
                    i++;
                }
                strSubstring = strReplace.substring(i);
            }
            jSONObject.put("danmaku", Proxy.getUrl() + "?do=appdanmu&vodName=" + str3 + "&vodIndex=" + strSubstring + "&vodUrl=" + str2);
            return jSONObject.toString();
        } catch (Exception e) {
            return str;
        }
    }

    /* renamed from: b */
    private static ArrayList m13b(JSONArray jSONArray) throws JSONException {
        ArrayList arrayList = new ArrayList();
        for (int i = 0; i < jSONArray.length(); i++) {
            Object obj = jSONArray.get(i);
            if (obj instanceof JSONObject) {
                arrayList.add(m14c((JSONObject) obj));
            } else if (obj instanceof JSONArray) {
                arrayList.add(m13b((JSONArray) obj));
            } else {
                arrayList.add(obj);
            }
        }
        return arrayList;
    }

    /* renamed from: c */
    private static HashMap m14c(JSONObject jSONObject) throws JSONException {
        HashMap map = new HashMap();
        Iterator<String> itKeys = jSONObject.keys();
        while (itKeys.hasNext()) {
            String next = itKeys.next();
            Object obj = jSONObject.get(next);
            if (obj instanceof JSONObject) {
                map.put(next, m14c((JSONObject) obj));
            } else if (obj instanceof JSONArray) {
                map.put(next, m13b((JSONArray) obj));
            } else {
                map.put(next, obj);
            }
        }
        return map;
    }

    public String categoryContent(String str, String str2, boolean z, HashMap<String, String> map) throws JSONException {
        JSONObject jSONObject;
        if (TextUtils.isEmpty(this.f21g)) {
            return new C2104g().toString();
        }
        HashMap map2 = new HashMap(this.f15a);
        String str3 = (String) this.f18d.get("category");
        if (!TextUtils.isEmpty(str3)) {
            map2.put("User-Agent", str3);
        }
        HashMap<String, String> map3 = new HashMap<String, String>(map) { // from class: com.github.catvod.spider.AppFox.3
            {
                put("area", map.containsKey("area") ? (String) map.get("area") : "全部");
                put("year", map.containsKey("year") ? (String) map.get("area") : "全部");
                put("lang", map.containsKey("lang") ? (String) map.get("area") : "全部");
                put("class", map.containsKey("class") ? (String) map.get("area") : "全部");
                put("sort", map.containsKey("sort") ? (String) map.get("area") : "全部");
            }
        };
        try {
            if (TextUtils.isEmpty(this.f26l) || this.f25k == 2) {
                JSONArray jSONArray = new JSONObject(C1254d.m2630x(this.f21g + "/api.php/Appfox/vodList?type_id=" + str + "&page=" + str2 + "&class=" + map3.get("class") + "&area=" + map3.get("area") + "&lang=" + map3.get("lang") + "&year=" + map3.get("year") + "&sort=" + map3.get("sort"), map2, this.f16b)).getJSONObject("data").getJSONArray("recommend_list");
                jSONObject = new JSONObject();
                jSONObject.put("list", jSONArray);
            } else {
                StringBuilder sb = new StringBuilder(this.f26l);
                sb.append("pg=");
                sb.append(str2);
                sb.append("&t=");
                sb.append(str);
                for (Map.Entry<String, String> entry : map3.entrySet()) {
                    if (!"全部".equals(entry.getValue())) {
                        sb.append("&");
                        sb.append(entry.getKey());
                        sb.append("=");
                        sb.append(entry.getValue());
                    }
                }
                jSONObject = new JSONObject(C1254d.m2630x(sb.toString(), map2, this.f16b));
            }
            if (this.f25k == 2 && jSONObject.has("list")) {
                JSONArray jSONArray2 = jSONObject.getJSONArray("list");
                for (int i = 0; i < jSONArray2.length(); i++) {
                    JSONObject jSONObject2 = jSONArray2.getJSONObject(i);
                    jSONObject2.put("vod_id", "msearch:" + jSONObject2.getString("vod_id"));
                }
            }
            return jSONObject.toString();
        } catch (Exception e) {
            e.printStackTrace();
            return new C2104g().toString();
        }
    }

    public String detailContent(List<String> list) throws JSONException {
        JSONObject jSONObject;
        String[] strArr;
        int i;
        String[] strArr2;
        Map<String, String> map = this.f15a;
        HashMap map2 = new HashMap(map);
        HashMap map3 = this.f18d;
        String str = (String) map3.get(map3.containsKey("detail") ? "detail" : "search");
        if (!TextUtils.isEmpty(str)) {
            map2.put("User-Agent", str);
        }
        try {
            String str2 = list.get(0);
            Iterator it = this.f23i.iterator();
            while (true) {
                if (!it.hasNext()) {
                    jSONObject = null;
                    break;
                }
                JSONObject jSONObject2 = (JSONObject) it.next();
                if (jSONObject2.getString("vod_id").equals(str2)) {
                    jSONObject = new JSONObject(jSONObject2.toString());
                    break;
                }
            }
            if (jSONObject == null) {
                if (TextUtils.isEmpty(this.f26l)) {
                    JSONArray jSONArray = new JSONObject(C1254d.m2630x(this.f21g + "/api.php/Appfox/vod?ac=detail&ids=" + str2, map2, this.f16b)).getJSONArray("list");
                    if (jSONArray.length() > 0) {
                        jSONObject = jSONArray.getJSONObject(0);
                    }
                } else {
                    String str3 = this.f26l;
                    if (str3.contains("?")) {
                        str3 = this.f26l.split("\\?")[0] + "?";
                    }
                    JSONArray jSONArray2 = new JSONObject(C1254d.m2630x(str3 + "ac=detail&ids=" + str2, map2, this.f16b)).getJSONArray("list");
                    if (jSONArray2.length() > 0) {
                        jSONObject = jSONArray2.getJSONObject(0);
                    }
                }
            }
            if (jSONObject == null) {
                return new JSONObject().put("list", new JSONArray()).toString();
            }
            vodname = jSONObject.getString("vod_name");
            String[] strArrSplit = jSONObject.getString("vod_play_from").split("\\$\\$\\$");
            String string = jSONObject.getString("vod_play_url");
            vodPlayUrl = string;
            String[] strArrSplit2 = string.split("\\$\\$\\$");
            try {
                HashMap map4 = new HashMap(map);
                String str4 = (String) map3.get("config");
                if (!TextUtils.isEmpty(str4)) {
                    map4.put("User-Agent", str4);
                }
                JSONObject jSONObject3 = new JSONObject(C1254d.m2630x(this.f21g + "/api.php/Appfox/config", map4, this.f16b));
                JSONArray jSONArrayOptJSONArray = jSONObject3.getJSONObject("data").optJSONArray("playerList");
                JSONArray jSONArrayOptJSONArray2 = jSONObject3.getJSONObject("data").optJSONArray("jiexiDataList");
                if (jSONArrayOptJSONArray != null && jSONArrayOptJSONArray2 != null) {
                    HashMap map5 = new HashMap();
                    for (int i2 = 0; i2 < jSONArrayOptJSONArray.length(); i2++) {
                        JSONObject jSONObject4 = jSONArrayOptJSONArray.getJSONObject(i2);
                        map5.put(jSONObject4.getString("playerCode"), jSONObject4);
                    }
                    ArrayList arrayList = new ArrayList();
                    for (String str5 : strArrSplit) {
                        if (map5.containsKey(str5)) {
                            JSONObject jSONObject5 = (JSONObject) map5.get(str5);
                            if (jSONObject5.getString("playerCode").equals(jSONObject5.getString("playerName"))) {
                                arrayList.add(str5);
                            } else {
                                arrayList.add(jSONObject5.getString("playerName") + "\u2005(" + str5 + ")");
                            }
                        } else {
                            arrayList.add(str5);
                        }
                    }
                    ArrayList arrayList2 = new ArrayList();
                    int i3 = 0;
                    while (i3 < strArrSplit.length) {
                        if (i3 >= strArrSplit2.length) {
                            strArr = strArrSplit2;
                            i = 1;
                        } else {
                            String[] strArrSplit3 = strArrSplit2[i3].split("#");
                            ArrayList arrayList3 = new ArrayList();
                            int length = strArrSplit3.length;
                            int i4 = 0;
                            while (i4 < length) {
                                String str6 = strArrSplit3[i4];
                                String[] strArrSplit4 = str6.split("\\$");
                                if (strArrSplit4.length >= 2) {
                                    StringBuilder sb = new StringBuilder();
                                    sb.append(strArrSplit4[0]);
                                    strArr2 = strArrSplit2;
                                    sb.append("$");
                                    sb.append(strArrSplit[i3]);
                                    sb.append("@");
                                    sb.append(strArrSplit4[1]);
                                    arrayList3.add(sb.toString());
                                } else {
                                    strArr2 = strArrSplit2;
                                    arrayList3.add(str6);
                                }
                                i4++;
                                strArrSplit2 = strArr2;
                            }
                            strArr = strArrSplit2;
                            arrayList2.add(TextUtils.join("#", arrayList3));
                            i = 1;
                        }
                        i3 += i;
                        strArrSplit2 = strArr;
                    }
                    jSONObject.put("vod_play_from", TextUtils.join("$$$", arrayList));
                    jSONObject.put("vod_play_url", TextUtils.join("$$$", arrayList2));
                    HashMap map6 = this.f19e;
                    map6.clear();
                    for (int i5 = 0; i5 < jSONArrayOptJSONArray2.length(); i5++) {
                        JSONObject jSONObject6 = jSONArrayOptJSONArray2.getJSONObject(i5);
                        if (jSONObject6.has("url") && jSONObject6.getString("url").startsWith("http")) {
                            map6.put(jSONObject6.getString("playerCode"), jSONObject6.getString("url"));
                        }
                    }
                    return new JSONObject().put("list", new JSONArray().put(jSONObject)).toString();
                }
                return new JSONObject().put("list", new JSONArray().put(jSONObject)).toString();
            } catch (Exception unused) {
                return new JSONObject().put("list", new JSONArray().put(jSONObject)).toString();
            }
        } catch (Exception e) {
            e.printStackTrace();
            return new JSONObject().put("list", new JSONArray()).toString();
        }
    }

    public String homeContent(boolean z) throws JSONException {
        if (TextUtils.isEmpty(this.f21g) || this.f25k == 0) {
            return new C2104g().toString();
        }
        HashMap map = new HashMap(this.f15a);
        String str = (String) this.f18d.get("home");
        if (!TextUtils.isEmpty(str)) {
            map.put("User-Agent", str);
        }
        JSONObject jSONObject = new JSONObject();
        JSONArray jSONArray = new JSONArray();
        JSONObject jSONObject2 = new JSONObject();
        try {
            if (TextUtils.isEmpty(this.f26l) || this.f25k == 2) {
                JSONArray jSONArray2 = new JSONObject(C1254d.m2630x(this.f21g + "/api.php/Appfox/init", map, this.f16b)).getJSONObject("data").getJSONArray("type_list");
                for (int i = 0; i < jSONArray2.length(); i++) {
                    JSONObject jSONObject3 = jSONArray2.getJSONObject(i);
                    String string = jSONObject3.getString("type_name");
                    if (!string.equals("全部") && !string.equals("QQ") && !string.equals("juo.one") && !string.contains("企鹅群")) {
                        JSONObject jSONObject4 = new JSONObject();
                        jSONObject4.put("type_id", jSONObject3.getString("type_id"));
                        jSONObject4.put("type_name", string);
                        jSONArray.put(jSONObject4);
                        m12a(jSONObject3, jSONObject2);
                    }
                }
            } else {
                jSONArray = new JSONObject(C1254d.m2630x(this.f26l.replaceAll("&$", "").replace("&ac=videolist", "").replace("ac=videolist&", "").replace("ac=videolist", "").replace("ac=detail", "ac=list"), map, this.f16b)).getJSONArray("class");
                JSONObject jSONObject5 = new JSONObject(C1254d.m2630x(this.f26l.replaceAll("&$", ""), map, this.f16b));
                jSONObject5.put("class", jSONArray);
                if (this.f25k == 2) {
                    JSONArray jSONArray3 = jSONObject5.getJSONArray("list");
                    for (int i2 = 0; i2 < jSONArray3.length(); i2++) {
                        jSONArray3.getJSONObject(i2).put("vod_id", "msearch:" + jSONArray3.getJSONObject(i2).getString("vod_id"));
                    }
                }
            }
            jSONObject.put("class", jSONArray);
            jSONObject.put("filters", jSONObject2);
        } catch (Exception e) {
            e.printStackTrace();
        }
        return jSONObject.toString();
    }

    public String homeVideoContent() throws JSONException {
        String str;
        if (TextUtils.isEmpty(this.f21g) || this.f25k == 0) {
            return new C2104g().toString();
        }
        if (!TextUtils.isEmpty(this.f26l) && this.f25k != 2) {
            return new C2104g().toString();
        }
        HashMap map = new HashMap(this.f15a);
        HashMap map2 = this.f18d;
        String str2 = (String) map2.get(map2.containsKey("homeVideo") ? "homeVideo" : "home");
        if (!TextUtils.isEmpty(str2)) {
            map.put("User-Agent", str2);
        }
        try {
            if (this.f17c == 2) {
                JSONArray jSONArray = new JSONObject(C1254d.m2630x(this.f21g + "/api.php/appfox/nav", map, this.f16b)).getJSONArray("data");
                String string = "";
                int i = 0;
                while (true) {
                    if (i >= jSONArray.length()) {
                        break;
                    }
                    if (jSONArray.get(i) instanceof JSONObject) {
                        string = jSONArray.getJSONObject(i).getString("navigationId");
                        break;
                    }
                    i++;
                }
                if (TextUtils.isEmpty(string)) {
                    return new C2104g().toString();
                }
                str = "nav_video?id=" + string;
            } else {
                str = "index";
            }
            JSONArray jSONArray2 = new JSONObject(C1254d.m2630x(this.f21g + "/api.php/Appfox/" + str, map, this.f16b)).getJSONArray("data");
            JSONArray jSONArray3 = new JSONArray();
            for (int i2 = 0; i2 < jSONArray2.length(); i2++) {
                JSONObject jSONObject = jSONArray2.getJSONObject(i2);
                JSONArray jSONArrayOptJSONArray = jSONObject.optJSONArray("banner");
                if (jSONArrayOptJSONArray != null) {
                    for (int i3 = 0; i3 < jSONArrayOptJSONArray.length(); i3++) {
                        jSONArray3.put(jSONArrayOptJSONArray.getJSONObject(i3));
                    }
                }
                JSONArray jSONArrayOptJSONArray2 = jSONObject.optJSONArray("categories");
                if (jSONArrayOptJSONArray2 != null) {
                    for (int i4 = 0; i4 < jSONArrayOptJSONArray2.length(); i4++) {
                        JSONArray jSONArrayOptJSONArray3 = jSONArrayOptJSONArray2.getJSONObject(i4).optJSONArray("videos");
                        if (jSONArrayOptJSONArray3 != null) {
                            for (int i5 = 0; i5 < jSONArrayOptJSONArray3.length(); i5++) {
                                jSONArray3.put(jSONArrayOptJSONArray3.getJSONObject(i5));
                            }
                        }
                    }
                }
            }
            if (this.f25k == 2) {
                for (int i6 = 0; i6 < jSONArray3.length(); i6++) {
                    JSONObject jSONObject2 = jSONArray3.getJSONObject(i6);
                    jSONObject2.put("vod_id", "msearch:" + jSONObject2.getString("vod_id"));
                }
            }
            return new JSONObject().put("list", jSONArray3).toString();
        } catch (Exception e) {
            e.printStackTrace();
            return new C2104g().toString();
        }
    }

    public void init(Context context, String str) throws JSONException {
        if (TextUtils.isEmpty(str)) {
            return;
        }
        try {
            boolean zStartsWith = str.startsWith("http");
            Map<String, String> map = this.f15a;
            HashMap map2 = this.f18d;
            if (zStartsWith) {
                this.f21g = str;
            } else {
                JSONObject jSONObject = new JSONObject(str);
                this.f21g = jSONObject.getString("host");
                if (jSONObject.has("ver") && jSONObject.getInt("ver") == 2) {
                    this.f17c = 2;
                }
                if (jSONObject.has("cms")) {
                    String strReplaceAll = jSONObject.getString("cms").replaceAll("/$", "");
                    this.f26l = strReplaceAll;
                    if (strReplaceAll.matches("^https?:\\/\\/.*\\/vod")) {
                        StringBuilder sb = new StringBuilder();
                        sb.append(this.f26l);
                        sb.append(this.f26l.contains("?") ? "&" : "?");
                        this.f26l = sb.toString();
                    }
                }
                if (jSONObject.has("from")) {
                    this.f22h = jSONObject.getString("from");
                }
                if (jSONObject.has("parse")) {
                    this.f20f.putAll(m14c(jSONObject.getJSONObject("parse")));
                }
                if (jSONObject.has("custom_first")) {
                    this.f24j = jSONObject.getInt("custom_first");
                }
                if (jSONObject.has("category")) {
                    this.f25k = jSONObject.getInt("category");
                }
                if (jSONObject.has("ua")) {
                    Object obj = jSONObject.get("ua");
                    if (obj instanceof String) {
                        ((HashMap) map).put("User-Agent", (String) obj);
                    } else if (obj instanceof JSONObject) {
                        JSONObject jSONObject2 = (JSONObject) obj;
                        if (jSONObject2.has("host")) {
                            map2.put("host", jSONObject2.getString("host"));
                        }
                        if (jSONObject2.has("config")) {
                            map2.put("config", jSONObject2.getString("config"));
                        }
                        if (jSONObject2.has("home")) {
                            map2.put("home", jSONObject2.getString("home"));
                        }
                        if (jSONObject2.has("category")) {
                            map2.put("category", jSONObject2.getString("category"));
                        }
                        if (jSONObject2.has("search")) {
                            map2.put("search", jSONObject2.getString("search"));
                        }
                        if (jSONObject2.has("parse")) {
                            map2.put("parse", jSONObject2.getString("parse"));
                        }
                        if (jSONObject2.has("player")) {
                            map2.put("player", jSONObject2.getString("player"));
                        }
                    }
                }
                if (jSONObject.has("timeout")) {
                    this.f16b = jSONObject.getInt("timeout");
                }
            }
            if (!this.f21g.matches("^https?:\\/\\/[a-zA-Z0-9-]+(\\.[a-zA-Z0-9-]+)*(:\\d+)?(\\/)?$")) {
                HashMap map3 = new HashMap(map);
                String str2 = (String) map2.get("host");
                if (!TextUtils.isEmpty(str2)) {
                    map3.put("User-Agent", str2);
                }
                String strM2630x = C1254d.m2630x(this.f21g, map3, this.f16b);
                try {
                    this.f21g = new JSONObject(strM2630x).getString("apiDomain");
                } catch (JSONException unused) {
                    this.f21g = strM2630x.trim();
                }
                if (this.f21g.startsWith("http")) {
                    this.f21g = this.f21g;
                }
            }
            this.f21g = this.f21g.replaceAll("/$", "");
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public String playerContent(String str, String str2, List<String> list) throws JSONException {
        int i;
        int i2;
        JSONObject jSONObject;
        f14a = str2;
        Pattern pattern = this.f27m;
        String[] strArrSplit = str2.split("@", 2);
        if (strArrSplit.length != 2) {
            return addDanmaku(new C2104g().toString());
        }
        String str3 = strArrSplit[0];
        int i3 = 1;
        String str4 = strArrSplit[1];
        HashMap map = new HashMap(this.f15a);
        HashMap map2 = this.f18d;
        String str5 = (String) map2.get("parse");
        if (!TextUtils.isEmpty(str5)) {
            map.put("User-Agent", str5);
        }
        String str6 = map2.containsKey("player") ? (String) map2.get("player") : "Mozilla/5.0 (iPhone; CPU iPhone OS 13_2_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.0.3 Mobile/15E148 Safari/604.1";
        ArrayList arrayList = new ArrayList();
        int i4 = this.f24j;
        HashMap map3 = this.f19e;
        HashMap map4 = this.f20f;
        if (i4 == 1) {
            arrayList.add(map4);
            arrayList.add(map3);
        } else {
            arrayList.add(map3);
            arrayList.add(map4);
        }
        try {
            if (pattern.matcher(str4).matches()) {
                i = 0;
                i2 = 0;
            } else {
                Iterator it = arrayList.iterator();
                String string = str4;
                i = 0;
                i2 = 0;
                while (it.hasNext()) {
                    Map map5 = (Map) it.next();
                    if (i == i3 || i2 == i3) {
                        break;
                    }
                    Iterator it2 = map5.entrySet().iterator();
                    while (true) {
                        if (it2.hasNext()) {
                            Map.Entry entry = (Map.Entry) it2.next();
                            if (((String) entry.getKey()).contains(str3)) {
                                Object value = entry.getValue();
                                if (value instanceof List) {
                                    Iterator it3 = ((List) value).iterator();
                                    while (true) {
                                        if (!it3.hasNext()) {
                                            break;
                                        }
                                        String string2 = it3.next().toString();
                                        if (!string2.startsWith("parse:")) {
                                            try {
                                                jSONObject = new JSONObject(C1254d.m2630x(string2 + str4, map, this.f16b));
                                            } catch (Exception unused) {
                                            }
                                            if (jSONObject.has("url") && jSONObject.getString("url").startsWith("http")) {
                                                string = jSONObject.getString("url");
                                                i = 1;
                                                break;
                                            }
                                        } else {
                                            string = string2.split("parse:")[1] + str4;
                                            i2 = 1;
                                            break;
                                        }
                                    }
                                } else {
                                    String string3 = value.toString();
                                    if (string3.startsWith("parse:")) {
                                        string = string3.split("parse:")[1] + str4;
                                        i2 = 1;
                                        break;
                                    }
                                    try {
                                        JSONObject jSONObject2 = new JSONObject(C1254d.m2630x(string3 + str4, map, this.f16b));
                                        if (!jSONObject2.has("url") || !jSONObject2.getString("url").startsWith("http")) {
                                            break;
                                        }
                                        string = jSONObject2.getString("url");
                                        i = 1;
                                        break;
                                    } catch (Exception unused2) {
                                    }
                                }
                                if (i == 1 || i2 == 1) {
                                    break;
                                }
                            }
                        }
                    }
                    i3 = 1;
                }
                str4 = string;
            }
            int i5 = (pattern.matcher(str4).matches() || i != 0) ? 0 : 1;
            JSONObject jSONObject3 = new JSONObject();
            jSONObject3.put("jx", i5);
            jSONObject3.put("parse", i2);
            jSONObject3.put("url", str4);
            jSONObject3.put("header", new JSONObject().put("User-Agent", str6));
            return addDanmaku(jSONObject3.toString());
        } catch (Exception e) {
            e.printStackTrace();
            return addDanmaku(new C2104g().toString());
        }
    }

    public String searchContent(String str, boolean z) {
        return searchContent(str, z, "1");
    }

    public String searchContent(String str, boolean z, String str2) throws JSONException {
        JSONObject jSONObject;
        if (TextUtils.isEmpty(this.f21g)) {
            return new C2104g().toString();
        }
        HashMap map = new HashMap(this.f15a);
        String str3 = (String) this.f18d.get("search");
        if (!TextUtils.isEmpty(str3)) {
            map.put("User-Agent", str3);
        }
        try {
            if (TextUtils.isEmpty(this.f26l)) {
                String str4 = this.f21g + "/api.php/Appfox/vod?ac=detail&wd=" + URLEncoder.encode(str);
                if (!TextUtils.isEmpty(this.f22h)) {
                    str4 = str4 + "&from=" + this.f22h;
                }
                jSONObject = new JSONObject(C1254d.m2630x(str4, map, this.f16b));
            } else {
                String str5 = this.f26l;
                if (str5.contains("?")) {
                    str5 = this.f26l.split("\\?")[0] + "?";
                }
                jSONObject = new JSONObject(C1254d.m2630x(str5 + "ac=detail&wd=" + URLEncoder.encode(str), map, this.f16b));
            }
            ArrayList arrayList = this.f23i;
            arrayList.clear();
            if (jSONObject.has("list")) {
                JSONArray jSONArray = jSONObject.getJSONArray("list");
                for (int i = 0; i < jSONArray.length(); i++) {
                    arrayList.add(jSONArray.getJSONObject(i));
                }
            }
            return jSONObject.toString();
        } catch (Exception e) {
            e.printStackTrace();
            return new C2104g().toString();
        }
    }
}