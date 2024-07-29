function merchantSlider() {
    $('.merchant-slide').owlCarousel({
        autoPlay: 3000, //Set AutoPlay to 6 seconds
        navigation : false, // Show next and prev buttons
        pagination : true,
        slideSpeed : 300,
        paginationSpeed : 400,
        stopOnHover : true,
        items : 4,
        itemsDesktop : [1000,4], //5 items between 1000px and 901px
        itemsDesktopSmall : [900,2], // betweem 900px and 601px
        itemsTablet: [600,2], //2 items between 600 and 0
        itemsMobile : [480,1] // itemsMobile disabled - inherit from itemsTablet option
    });
}
var app = angular.module('ovoApp', ['ngSanitize']);
var translationsEN = {
  HEADLINE: 'Download OVO and enjoy the benefits.',
  PARAGRAPH: 'OVO is a digital platform that aims to simplify your life by providing amazing rewards & deals through our merchant partners, simple payment and smart financial services.',
  BENEFIT_1: 'OVO Points',
  BENEFIT_TEXT_1: 'Redeem your OVO Points with amazing deals and to transact at our merchant partners.',
  BENEFIT_2: 'Simple payment',
  BENEFIT_TEXT_2: 'Enjoy the simple payment with OVO Cash (e-money that can be accessed through OVO).',
  BENEFIT_3: 'Amazing deals',
  BENEFIT_TEXT_3: 'Discover amazing deals that are available in DEALS menu.',
  BENEFIT_4: 'Manage & monitor your expenses',
  BENEFIT_TEXT_4: 'Smart way to manage & monitor your expenses with OVO.',
  BENEFIT_5: 'Easy & quick transfer',
  BENEFIT_TEXT_5: 'Easy & quick transfer between OVO accounts or bank accounts.',
  HEADLINE_DEALS: 'Find amazing deals from our merchant partners :',
  DEALS_TEXT_FINDMORE: 'Find more deals on OVO apps.',
  PARTICIPATING_TEXT: 'Participating merchants :',
  SUBSCRIPTION_TEXT: 'Subscribe OVO now! and get Mataharimal.com voucher.',
  BUTTON_LANG_ID: 'Indonesia &nbsp;<i class="ion-ios-arrow-down"></i>',
  BUTTON_LANG_EN: 'English &nbsp;<i class="ion-ios-arrow-down"></i>'
};
var translationsID = {
  HEADLINE: 'Download OVO dan dapatkan manfaatnya.',
  PARAGRAPH: 'OVO merupakan sarana digital untuk memudahkan hidup Anda dengan menyediakan beragam penawaran menarik melalui berbagai merchant rekanan, pembayaran yang mudah, dan layanan finansial yang cerdas.',
  BENEFIT_1: 'OVO Points',
  BENEFIT_TEXT_1: 'Tukarkan OVO Points dengan beragam penawaran menarik serta untuk bertransaksi di berbagai merchant rekanan.',
  BENEFIT_2: 'Cara pembayaran yang mudah',
  BENEFIT_TEXT_2: 'Rasakan kemudahan transaksi dengan menggunakan OVO Cash (uang elektronik yang dapat diakses melalui OVO).',
  BENEFIT_3: 'Penawaran menarik',
  BENEFIT_TEXT_3: 'Temukan beragam penawaran menarik dari berbagai merchant rekanan di laman DEALS pada aplikasi OVO.',
  BENEFIT_4: 'Kelola & monitor pengeluaran',
  BENEFIT_TEXT_4: 'Kelola & monitor pengeluaran Anda dengan cerdas, menggunakan beragam kategori yang tersedia.',
  BENEFIT_5: 'Transfer dengan mudah & cepat',
  BENEFIT_TEXT_5: 'Transfer dengan mudah & cepat antar sesama pengguna OVO atau ke rekening bank lain.',
  HEADLINE_DEALS: 'Temukan beragam penawaran menarik dari berbagai merchant rekanan :',
  DEALS_TEXT_FINDMORE: 'Temukan penawaran lainnya di aplikasi OVO.',
  PARTICIPATING_TEXT: 'Berikut merchant yang berpartisipasi :',
  SUBSCRIPTION_TEXT: 'Daftar OVO sekarang & dapatkan voucher MatahariMall.com!',
  BUTTON_LANG_ID: 'Indonesia &nbsp;<i class="ion-ios-arrow-down"></i>',
  BUTTON_LANG_EN: 'English &nbsp;<i class="ion-ios-arrow-down"></i>'
};

var app = angular.module('ovoApp', ['pascalprecht.translate'], ['ngSanitize']);
app.config(['$translateProvider', function ($translateProvider) {
  // add translation tables
  $translateProvider.translations('en', translationsEN);
  $translateProvider.translations('id', translationsID);
  $translateProvider.preferredLanguage('id');
  $translateProvider.fallbackLanguage('id');
}]);
spreadsheet = "1qo1IHleHGShhTMAVRQTH-DD60oKeIgOBwTbWV6Gce1M";
app.controller('translatorController', ['$translate', '$scope', '$http', function ($translate, $scope) {
  $scope.changeLanguage = function (langKey) {
    $translate.use(langKey);
  };
  $http({url: 'https://spreadsheets.google.com/feeds/list/'+spreadsheet+'/1/public/values?alt=json',method: "GET"})
    .then(function(response) {
        $scope.banners = response.data.feed.entry;
        setTimeout(function() {
            merchantSlider( $(".merchant-slide") );
        }, 300);
    });
}]);

