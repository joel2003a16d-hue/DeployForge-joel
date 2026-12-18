package com.example.deployforge;

import android.app.Activity;
import android.os.Bundle;
import android.graphics.Color;
import android.graphics.Typeface;
import android.view.Gravity;
import android.view.View;
import android.widget.*;

public class MainActivity extends Activity {
    private LinearLayout root;
    private TextView output;

    @Override public void onCreate(Bundle saved) {
        super.onCreate(saved);
        getWindow().setStatusBarColor(Color.rgb(20,33,61));
        getWindow().setNavigationBarColor(Color.rgb(20,33,61));
        ScrollView scroll = new ScrollView(this);
        root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setPadding(dp(20), dp(24), dp(20), dp(28));
        root.setBackgroundColor(Color.rgb(245,247,251));
        scroll.addView(root);
        setContentView(scroll);

        TextView brand = new TextView(this);
        brand.setText("DEPLOYFORGE");
        brand.setTextSize(12); brand.setLetterSpacing(.16f);
        brand.setTextColor(Color.rgb(49,94,251));
        brand.setTypeface(null, Typeface.BOLD);
        root.addView(brand);

        TextView title = new TextView(this);
        title.setText("Panel de despliegue");
        title.setTextSize(27); title.setTextColor(Color.rgb(20,33,61));
        title.setTypeface(null, Typeface.BOLD);
        LinearLayout.LayoutParams tp = params(-1, -2); tp.topMargin=dp(8);
        root.addView(title,tp);

        TextView sub = new TextView(this);
        sub.setText("Vista previa Android · versión 0.2.0");
        sub.setTextSize(14); sub.setTextColor(Color.DKGRAY);
        LinearLayout.LayoutParams sp = params(-1,-2); sp.topMargin=dp(5);
        root.addView(sub,sp);

        card("Estado del proyecto",
            "La interfaz Android está preparada como prototipo. El motor original todavía no realiza despliegues reales.");
        card("Entorno detectado", "Android · " + android.os.Build.VERSION.RELEASE +
            " · " + android.os.Build.SUPPORTED_ABIS[0]);
        addButton("Ver versión", v -> show("DeployForge Android Preview 0.2.0"));
        addButton("Consultar estado", v -> show("No hay paquetes registrados. El módulo Status del código original es un esqueleto."));
        addButton("Validar compatibilidad", v -> show("Este teléfono ejecuta Android. El código original comprueba Windows/Linux/macOS genéricos, pero aún no implementa un destino Android."));
        addButton("Preparar despliegue", v -> show("Acción bloqueada en esta versión: el motor original solo contiene marcadores para descargas, comandos y comprobaciones. No es seguro simular un despliegue real."));
        output = new TextView(this);
        output.setText("Selecciona una opción para ver información.");
        output.setTextSize(14); output.setTextColor(Color.rgb(40,50,70));
        output.setPadding(dp(14),dp(14),dp(14),dp(14));
        output.setBackgroundColor(Color.WHITE);
        LinearLayout.LayoutParams op=params(-1,-2); op.topMargin=dp(18);
        root.addView(output,op);

        TextView warning = new TextView(this);
        warning.setText("Seguridad: no instales Setup.exe ni desactives el antivirus. Esta app no ejecuta comandos ni modifica archivos del sistema.");
        warning.setTextSize(12); warning.setTextColor(Color.rgb(145,65,20));
        warning.setPadding(dp(12),dp(12),dp(12),dp(12));
        warning.setBackgroundColor(Color.rgb(255,241,224));
        LinearLayout.LayoutParams wp=params(-1,-2); wp.topMargin=dp(16);
        root.addView(warning,wp);
    }

    private void card(String heading, String body) {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        box.setPadding(dp(15),dp(14),dp(15),dp(14));
        box.setBackgroundColor(Color.WHITE);
        LinearLayout.LayoutParams p=params(-1,-2); p.topMargin=dp(15);
        root.addView(box,p);
        TextView h=new TextView(this); h.setText(heading); h.setTextSize(16);
        h.setTypeface(null,Typeface.BOLD); h.setTextColor(Color.rgb(20,33,61));
        box.addView(h);
        TextView b=new TextView(this); b.setText(body); b.setTextSize(13);
        b.setTextColor(Color.DKGRAY);
        LinearLayout.LayoutParams bp=params(-1,-2); bp.topMargin=dp(7); box.addView(b,bp);
    }
    private void addButton(String text, View.OnClickListener listener) {
        Button b=new Button(this); b.setText(text); b.setAllCaps(false);
        LinearLayout.LayoutParams p=params(-1,-2); p.topMargin=dp(10);
        root.addView(b,p); b.setOnClickListener(listener);
    }
    private void show(String s) { output.setText(s); }
    private int dp(int x) { return (int)(x*getResources().getDisplayMetrics().density+.5f); }
    private LinearLayout.LayoutParams params(int w,int h) { return new LinearLayout.LayoutParams(w,h); }
}
