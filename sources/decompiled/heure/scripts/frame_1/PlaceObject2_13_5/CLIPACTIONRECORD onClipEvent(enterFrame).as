onClipEvent(enterFrame){
   if(_root.ok == 1)
   {
      this._parent.hr._alpha = 100;
      this._parent.mt._alpha = 100;
      this._parent.sd._alpha = 100;
      this._parent.rindonrd._alpha = 100;
      this._alpha = 100;
   }
   _root.seconde++;
   if(_root.seconde >= 60)
   {
      _root.seconde = 0;
      _root.minute++;
   }
   heureangle = 360 * _root.heure / 12 + 360 * _root.minute / 720;
   minuteangle = 360 * _root.minute / 60 + 360 * _root.seconde / 3600;
   secondeangle = 360 * _root.seconde / 60;
   _root.sd._rotation = secondeangle;
   _root.mt._rotation = minuteangle;
   _root.hr._rotation = heureangle;
}
