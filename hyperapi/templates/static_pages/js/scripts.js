(function($) {
	// "use strict";
	// jQuery(document).ready(function() {
	// 	jQuery('#popup-desktop .close').click(function() {
	// 		jQuery('#popup-desktop').fadeOut();
	// 	});
	// 	var visits = jQuery.cookie('visits') || 0;
	// 	visits++;

	// 	jQuery.cookie('visits', visits, { expires: 1, path: '/' });

	// 	console.debug(jQuery.cookie('visits'));

	// 	if (jQuery.cookie('visits') > 1) {
	// 		jQuery('#popup-desktop').modal('hide');
	// 	} else {
	// 		var pageHeight = jQuery(document).height();
	// 		jQuery('#popup-desktop').modal('show');
	// 	}

	// 	if (jQuery.cookie('noShowWelcome')) { jQuery('#popup-desktop').hide(); }
	// });

	// jQuery(document).mouseup(function(e) {
	// 	var container = jQuery('#popup-desktop');

	// 	if (!container.is(e.target) && container.has(e.target).length === 0) {
	// 		container.fadeOut();
	// 		jQuery('#active-popup').fadeOut();
	// 	}

	// });

	// $(".hyper-app-slide").owlCarousel({
	// 	autoPlay: 3000, //Set AutoPlay to 6 seconds
	// 	navigation: false, // Show next and prev buttons
	// 	pagination: true,
	// 	slideSpeed: 600,
	// 	paginationSpeed: 400,
	// 	stopOnHover: true,
	// 	singleItem: true
	// });
	// $(".merchant-slide").owlCarousel({
	// 	autoPlay: 3000, //Set AutoPlay to 6 seconds
	// 	navigation: false, // Show next and prev buttons
	// 	pagination: true,
	// 	slideSpeed: 300,
	// 	paginationSpeed: 400,
	// 	stopOnHover: true,
	// 	items: 4,
	// 	itemsDesktop: [1000, 4], //5 items between 1000px and 901px
	// 	itemsDesktopSmall: [900, 2], // betweem 900px and 601px
	// 	itemsTablet: [600, 2], //2 items between 600 and 0
	// 	itemsMobile: [480, 1] // itemsMobile disabled - inherit from itemsTablet option
	// });
	// $('input[type=radio]').on('change', function() {
	// 	$(this).closest("form").submit();
	// });

	// // Validator
	// $('#hyper-embedded-subscribe-form').validator({
	// 	delay: 100,
	// 	feedback: {
	// 		success: 'ion-checkmark-round',
	// 		error: 'ion-close-round'
	// 	}
	// });
	// $('#hyper-embedded-subscribe-form-footer').validator({
	// 	delay: 100,
	// 	feedback: {
	// 		success: 'ion-checkmark-round',
	// 		error: 'ion-close-round'
	// 	}
	// });


	// function onScrollAnimations() {
	// 	$('.wp-1').waypoint(function() {
	// 		$('.wp-1').addClass('animated fadeInUp');
	// 	}, {
	// 		offset: '75%'
	// 	});
	// 	$('.wp-2').waypoint(function() {
	// 		$('.wp-2').addClass('animated fadeInUp');
	// 	}, {
	// 		offset: '75%'
	// 	});
	// 	$('.wp-3').waypoint(function() {
	// 		$('.wp-3').addClass('animated fadeInUp');
	// 	}, {
	// 		offset: '75%'
	// 	});
	// 	$('.wp-4').waypoint(function() {
	// 		$('.wp-4').addClass('animated fadeInUp');
	// 	}, {
	// 		offset: '75%'
	// 	});
	// 	$('.wp-5').waypoint(function() {
	// 		$('.wp-5').addClass('animated fadeInUp');
	// 	}, {
	// 		offset: '75%'
	// 	});
	// }

	// function scrollToTop() {
	// 	$('.scroll-top').on('click', function() {
	// 		$('html, body').animate({
	// 			scrollTop: 0
	// 		}, 1000);
	// 		return false;
	// 	});
	// }

	// function init() {
	// 	onScrollAnimations();
	// 	scrollToTop();
	// }

	// init();

	$('.box__title').on('click',function() {
        if( !$(this).hasClass('active') ){
        	$('.box').removeClass('active-box');
        	$(this).parents('.box').addClass('active-box');
            $('.box__title').removeClass('active');
            $(this).addClass('active');
            $('.box__content').slideUp('fast');
            $(this).next('.box__content').slideDown('fast');
        }else{
        	$('.box').removeClass('active-box');
            $('.box__title').removeClass('active');
            $('.box__content').slideUp('fast');
        }
    });

})(jQuery);
