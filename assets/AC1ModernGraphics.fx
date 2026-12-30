// SPDX-License-Identifier: MIT
// AC1ModernGraphics. Sombras de contacto e iluminación indirecta en pantalla para SDR.
// Reconstrucción de la geometría visible desde la profundidad de Direct3D.
// AC1_VIEW 0 = game, 1 = depth, 2 = contact shadows, 3 = before/after.
#ifndef AC1_VIEW
#define AC1_VIEW 0
#endif
#ifndef AC1_STEPS
#define AC1_STEPS 7
#endif
texture ACColor : COLOR;
texture ACDepth : DEPTH;
sampler Scene { Texture = ACColor; AddressU=CLAMP; AddressV=CLAMP; };
sampler Depth { Texture = ACDepth; MinFilter=POINT; MagFilter=POINT; AddressU=CLAMP; AddressV=CLAMP; };
texture ACShade { Width=BUFFER_WIDTH/2; Height=BUFFER_HEIGHT/2; Format=RGBA16F; };
sampler Shade { Texture=ACShade; MinFilter=POINT; MagFilter=POINT; AddressU=CLAMP; AddressV=CLAMP; };
texture ACBounce { Width=BUFFER_WIDTH/2; Height=BUFFER_HEIGHT/2; Format=RGBA8; };
sampler Bounce { Texture=ACBounce; MinFilter=POINT; MagFilter=POINT; AddressU=CLAMP; AddressV=CLAMP; };
static const float2 texel=float2(BUFFER_RCP_WIDTH, BUFFER_RCP_HEIGHT);
static const float3 pesos=float3(0.2126,0.7152,0.0722);
static const float2 escala=float2(float(BUFFER_WIDTH)/float(BUFFER_HEIGHT),1.0)*1.12;

void Triangulo(uint id:SV_VertexID, out float4 pos:SV_Position, out float2 uv:TEXCOORD) {
    uv=float2(id==1 ? 2.0 : 0.0, id==2 ? 2.0 : 0.0);
    pos=float4(uv*float2(2.0,-2.0)+float2(-1,1),0,1);
}
float distancia(float2 uv) {
    float z=tex2Dlod(Depth,float4(uv,0,0)).r;
    return rcp(max(0.00006,1.00006-z));
}
float3 punto(float2 uv) {
    return float3((uv-0.5)*escala,1)*distancia(uv);
}
float3 tangente(float2 uv, float2 d, float3 p) {
    float3 a=p-punto(uv-d);
    float3 b=punto(uv+d)-p;
    return abs(a.z)<abs(b.z)?a:b;
}
// Cada plano atraviesa la vista y dos rayos de la semiesfera del material.
// Integramos en cada dirección la fracción de luz que tapa el horizonte.
// Un intercalado espacial fijo evita ruido que cambie entre fotogramas.
float area(float h, float c, float s) {
    return 0.25*(c+2.0*h*s-(cos(2*h)*c+sin(2*h)*s));
}
float arco(float x) {
    x=clamp(x,-1,1);
    float t=abs(x);
    float a=sqrt(1-t)*(1.57079633-0.2121144*t+t*t*(0.0742610-0.0187293*t));
    return x<0 ? 3.14159265-a : a;
}
void Contacto(float4 pos:SV_Position,float2 uv:TEXCOORD, out float4 oscuridad:SV_Target0, out float4 reflejo:SV_Target1) {
    float2 q=uv+texel*0.5;
    float3 p=punto(q);
    // La geometría muy lejana no aporta oclusión perceptible. Al omitirla se
    // evitan lecturas redundantes sobre los cielos y el fondo de los valles.
    if (p.z>860.0 || p.z<=1.5) {
        float l=dot(tex2Dlod(Scene,float4(q,0,0)).rgb,pesos);
        oscuridad=float4(0.0,log2(p.z),l,l);
        reflejo=0;
        return;
    }
    float3 dx=tangente(q,float2(texel.x,0),p);
    float3 dy=tangente(q,float2(0,texel.y),p);
    float3 normal=normalize(cross(dy,dx));
    float3 ojo=normalize(-p);
    float px=BUFFER_HEIGHT/(escala.y*p.z);
    float radio=clamp(17.5*px,10.0,255.0);
    float ruido=frac(52.982*frac(dot(floor(pos.xy),float2(0.06711056,0.00583715))));
    float fase=ruido*0.78539816;
    float2 v=float2(cos(fase),sin(fase));
    float3 luz=0;
    float ao=0.0, areaTotal=0.0;
    float3 colorCentro=tex2Dlod(Scene,float4(q,0,0)).rgb;
    float lCentro=dot(colorCentro,pesos);
    float base=lCentro*4.0, nBase=4.0;
    [loop] for (int i=0;i<4;i++) {
        float3 eje=float3(v,0);
        eje=normalize(eje-ojo*dot(eje,ojo));
        float a=dot(normal,eje);
        float b=max(dot(normal,ojo),0.00005);
        float lenN=max(0.001,sqrt(a*a+b*b));
        float c=saturate(b/lenN), sn=a/lenN;
        float phi=arco(c)*sign(a);
        float margen=lenN*(c+phi*sn);
        float vis=0.0;
        float3 entrante=0;
        float suma=0;
        [unroll] for (int lado=-1;lado<=1;lado+=2) {
            float limite=-sn*lado;
            float horizonte=limite;
            float azar=frac(0.75487766*float(i)+ruido*6.0+0.38*lado);
            [loop] for(int j=0;j<AC1_STEPS;j++){
                float t=(float(j)+0.22+0.76*azar)/float(AC1_STEPS);
                float2 offset=round(v*lado*(1.9+radio*t*t));
                float2 u=q+texel*offset;
                float3 d=punto(u)-p;
                float l2=max(dot(d,d),0.00001);
                float att=(1.0-smoothstep(19.0,313.0,l2))/(1.0+0.0065*l2);
                att*=saturate(30.0*min(min(u.x,u.y),min(1.0-u.x,1.0-u.y)));
                float ct=dot(d, ojo)*rsqrt(l2)-0.024;
                float h=lerp(limite,ct,att);
                float extra=max(0.0,h-horizonte);
                horizonte=max(horizonte,h);
                float3 superficie=tex2Dlod(Scene,float4(u,0,0)).rgb;
                float peso=att/(1.0+0.14*l2);
                base+=dot(superficie,pesos)*peso;
                nBase+=peso;
                entrante+=extra*superficie*superficie;
                suma+=extra;
            }
            vis+=area(lado*arco(horizonte),c,sn);
        }
        float bloqueo=max(margen-lenN*vis,0.0);
        luz+=entrante*(bloqueo/(suma+0.02));
        ao+=bloqueo;
        areaTotal+=margen;
        v=float2(v.x-v.y,v.x+v.y)*0.70710678;
    }
    float inv=smoothstep(1.5,4.0,p.z)*(1.0-smoothstep(315.0,860.0,p.z))/max(areaTotal,0.25);
    oscuridad=float4(min(0.87,ao*inv),log2(p.z),base/nBase,lCentro);
    reflejo=float4(saturate(luz*(inv*2.0)),1.0);
}
// Acutancia local en luminancia. El límite se calcula a partir de los
// vecinos para no dibujar líneas artificiales en transparencias y tejados.
float microdetalle(float2 uv,float y,float lejania) {
    float x=dot(tex2D(Scene,uv+float2(texel.x,0)).rgb,pesos);
    float w=dot(tex2D(Scene,uv-float2(texel.x,0)).rgb,pesos);
    float n=dot(tex2D(Scene,uv-float2(0,texel.y)).rgb,pesos);
    float s=dot(tex2D(Scene,uv+float2(0,texel.y)).rgb,pesos);
    float a=min(min(x,w),min(n,s)), b=max(max(x,w),max(n,s));
    float fuerte=smoothstep(0.11,0.42,b-a);
    float nitidez=(0.455-0.54*lejania)*(1.0-fuerte);
    float yDif=y-0.25*(x+w+n+s);
    return clamp(yDif*nitidez,-0.022,0.022);
}
float4 Revelado(float4 pos:SV_Position,float2 uv:TEXCOORD):SV_Target {
    float3 c=tex2D(Scene,uv).rgb;
    float y=dot(c,pesos);
    float z=distancia(uv);
    float logZ=log2(z);
#if AC1_VIEW == 1
    return float4(saturate(logZ/12.0).xxx,1.0);
#else
    float3 sum=float3(0.0,0.0,0.0);
    float3 indirecta=float3(0,0,0);
    float2 centro=(floor(pos.xy*0.5)+0.5)*texel*2;
    if (z<870.0) {
        [unroll] for(int j=-1;j<=1;j++){
            [unroll] for(int i=-1;i<=1;i++) {
                float2 k=float2(i,j);
                float4 s=tex2Dlod(Shade,float4(centro+texel*2*k,0,0));
                float2 d=k+(centro-uv)/(2.0*texel);
                float w=exp2(-0.67*dot(d,d)-86.0*abs(s.g-logZ)-3.0*abs(s.a-y));
                sum+=float3(s.r,s.b,1.0)*w;
                indirecta+=tex2Dlod(Bounce,float4(centro+texel*2*k,0,0)).rgb*w;
            }
        }
    }
    float oclusion=sum.x/(sum.z+0.12);
#if AC1_VIEW == 2
    return float4((1.0-oclusion).xxx,1.0);
#else
    float base=(sum.y+y*0.2)/(sum.z+0.2);
    // Atenuar la iluminación indirecta en superficies ya soleadas y conservar el blanco de la interfaz.
    float sombra=smoothstep(0.013,0.135,y)*(1.0-smoothstep(0.59,0.93,y));
    float proteccion=smoothstep(0.012,0.155,y)*(1.0-smoothstep(0.8,0.965,y));
    float lejania=smoothstep(1450.0,6400.0,z);
    float local=clamp((y-base)*0.19,-0.031,0.031)+microdetalle(uv,y,lejania);
    // Curva de exposición, con una transición suave en sombras y altas luces.
    float curva=1.735*y-1.085 + 0.116*(1.0-smoothstep(0.0,0.26,y));
    float luminancia=y+y*(1.0-y)*curva+local*proteccion;
    float minRGB=min(c.x,min(c.y,c.z)), maxRGB=max(c.x,max(c.y,c.z));
    float sat=1.0+proteccion*0.238*(1.0-0.75*(maxRGB-minRGB));
    // Conservar el tono en los rojos y el blanco de las telas. Limitar los canales
    // de forma conjunta antes de aplicar el balance de color.
    float satMax=min(luminancia/(y-minRGB+0.001),(1.0-luminancia)/(maxRGB-y+0.001));
    float3 color=luminancia+(c-y)*min(sat,max(0.0,1.04*satMax));
    float tinte=smoothstep(0.18,0.78,y);
    color*=lerp(float3(0.965,0.997,1.042),float3(1.028,1.005,0.969),tinte)*proteccion+1.0-proteccion;
    float2 xy=uv*2.0-1.0;
    float borde=smoothstep(0.47,2.1,dot(xy,xy));
    float3 luz=min(0.7*oclusion,indirecta*(0.50/(sum.z+0.12)));
    float3 atenuacion=1.0-1.055*sombra*oclusion;
    color*=sqrt(max(0.05,atenuacion+1.22*sombra*luz));
    // Perspectiva atmosférica de baja intensidad para separar crestas y horizonte.
    float aire=lejania*smoothstep(0.09,0.39,y)*(1.0-smoothstep(0.86,0.99,y));
    color=lerp(color,float3(0.57,0.665,0.76),0.094*aire);
    color*=1.0-0.055*borde*proteccion;
    // Transferencia de salida SDR, con protección de negros, texto y blancos puros.
    float3 x=saturate(color);
    float3 codificado=max(0.0,1.055*pow(max(x,0.0031308),1.0/2.4)-0.055);
    codificado=min(codificado,12.92*x);
    float adaptacion=0.86-0.18*smoothstep(0.46,0.82,y);
    float mezcla=adaptacion*smoothstep(0.001,0.033,y)*(1.0-smoothstep(0.89,0.995,y));
    color=lerp(c,codificado,mezcla);
#if AC1_VIEW == 3
    if (uv.x < 0.5) return float4(c,1.0);
#endif
    return float4(saturate(color),1.0);
#endif
#endif
}
technique AC1ModernGraphics {
    pass { VertexShader=Triangulo; PixelShader=Contacto; RenderTarget0=ACShade; RenderTarget1=ACBounce; }
    pass { VertexShader=Triangulo; PixelShader=Revelado; }
}
